(function () {
  'use strict';

  const { THEMES, ALL_EFFECTS, EFFECT_LABELS } = window.HematiScreensaver;

  const selIdle = document.getElementById('selIdle');
  const selEffect = document.getElementById('selEffect');
  const selTheme = document.getElementById('selTheme');
  const selSpeed = document.getElementById('selSpeed');
  const chkLabel = document.getElementById('chkLabel');
  const btnLaunch = document.getElementById('btnLaunch');
  const btnPreview = document.getElementById('btnPreview');

  for (const key of ['random'].concat(ALL_EFFECTS)) {
    const opt = document.createElement('option');
    opt.value = key;
    opt.textContent = EFFECT_LABELS[key] || key;
    selEffect.appendChild(opt);
  }
  for (const th of THEMES) {
    const opt = document.createElement('option');
    opt.value = th.id;
    opt.textContent = th.name;
    selTheme.appendChild(opt);
  }

  chrome.storage.sync.get(['idleMinutes', 'hematiConfig'], (res) => {
    const idleMinutes = typeof res.idleMinutes === 'number' ? res.idleMinutes : 5;
    const cfg = Object.assign({ effect: 'random', theme: 'hackerman', speed: 1.0, showLabel: false }, res.hematiConfig || {});
    selIdle.value = String(idleMinutes);
    selEffect.value = cfg.effect;
    selTheme.value = cfg.theme;
    selSpeed.value = String(cfg.speed);
    chkLabel.checked = Boolean(cfg.showLabel);
  });

  function save() {
    const idleMinutes = parseInt(selIdle.value, 10) || 0;
    const hematiConfig = {
      effect: selEffect.value,
      theme: selTheme.value,
      speed: parseFloat(selSpeed.value) || 1.0,
      showLabel: chkLabel.checked
    };
    chrome.storage.sync.set({ idleMinutes, hematiConfig }, () => {
      chrome.runtime.sendMessage({ type: 'updateIdle', idleMinutes });
    });
  }

  selIdle.addEventListener('change', save);
  selEffect.addEventListener('change', save);
  selTheme.addEventListener('change', save);
  selSpeed.addEventListener('change', save);
  chkLabel.addEventListener('change', save);

  btnLaunch.addEventListener('click', () => {
    save();
    chrome.runtime.sendMessage({ type: 'launchNow', exitOnInput: true }, () => window.close());
  });

  btnPreview.addEventListener('click', () => {
    save();
    chrome.runtime.sendMessage({ type: 'launchNow', exitOnInput: false }, () => window.close());
  });
})();
