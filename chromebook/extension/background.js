const DEFAULT_SETTINGS = {
  idleMinutes: 5,
  hematiConfig: {
    effect: 'random',
    theme: 'hackerman',
    speed: 1.0,
    showLabel: false
  }
};

let activeWindowId = null;

function applyIdleInterval(minutes) {
  const m = Number(minutes) || 0;
  if (m > 0) {
    chrome.idle.setDetectionInterval(Math.max(15, Math.round(m * 60)));
  }
}

function loadAndConfigureIdle() {
  chrome.storage.sync.get(['idleMinutes'], (res) => {
    const mins = res && typeof res.idleMinutes === 'number' ? res.idleMinutes : DEFAULT_SETTINGS.idleMinutes;
    applyIdleInterval(mins);
  });
}

function launchScreensaver(exitOnInput) {
  if (activeWindowId !== null) {
    chrome.windows.update(activeWindowId, { focused: true, state: 'fullscreen' }).catch(() => {
      activeWindowId = null;
    });
    return;
  }

  const url = chrome.runtime.getURL('screensaver.html' + (exitOnInput ? '?exitOnInput=1' : ''));
  chrome.windows.create({
    url,
    type: 'popup',
    state: 'fullscreen',
    focused: true
  }, (win) => {
    if (chrome.runtime.lastError || !win) return;
    activeWindowId = win.id;
    try { chrome.power.requestKeepAwake('display'); } catch (_) {}
  });
}

chrome.windows.onRemoved.addListener((winId) => {
  if (winId === activeWindowId) {
    activeWindowId = null;
    try { chrome.power.releaseKeepAwake(); } catch (_) {}
  }
});

chrome.idle.onStateChanged.addListener((newState) => {
  if (newState !== 'idle') return;
  chrome.storage.sync.get(['idleMinutes'], (res) => {
    const mins = res && typeof res.idleMinutes === 'number' ? res.idleMinutes : DEFAULT_SETTINGS.idleMinutes;
    if (mins > 0) {
      launchScreensaver(true);
    }
  });
});

chrome.runtime.onMessage.addListener((msg, _sender, sendResponse) => {
  if (msg && msg.type === 'launchNow') {
    launchScreensaver(Boolean(msg.exitOnInput));
    sendResponse({ ok: true });
  } else if (msg && msg.type === 'updateIdle') {
    applyIdleInterval(msg.idleMinutes);
    sendResponse({ ok: true });
  }
});

chrome.runtime.onInstalled.addListener(() => {
  chrome.storage.sync.get(['idleMinutes', 'hematiConfig'], (res) => {
    const patch = {};
    if (typeof res.idleMinutes !== 'number') patch.idleMinutes = DEFAULT_SETTINGS.idleMinutes;
    if (!res.hematiConfig) patch.hematiConfig = DEFAULT_SETTINGS.hematiConfig;
    if (Object.keys(patch).length) chrome.storage.sync.set(patch);
    applyIdleInterval(patch.idleMinutes ?? res.idleMinutes);
  });
});

chrome.runtime.onStartup.addListener(loadAndConfigureIdle);
loadAndConfigureIdle();
