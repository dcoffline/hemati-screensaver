(function () {
  'use strict';

  const STORAGE_KEY = 'hematiScreensaverConfig';
  const { THEMES, ALL_EFFECTS, EFFECT_LABELS, HematiEngine } = window.HematiScreensaver;

  const params = new URLSearchParams(window.location.search);
  const exitOnInput = params.get('exitOnInput') === '1';

  const canvas = document.getElementById('canvas');
  const hud = document.getElementById('hud');
  const hint = document.getElementById('hint');
  const selEffect = document.getElementById('selEffect');
  const selTheme = document.getElementById('selTheme');
  const selSpeed = document.getElementById('selSpeed');
  const chkLabel = document.getElementById('chkLabel');
  const btnNext = document.getElementById('btnNext');
  const btnFull = document.getElementById('btnFull');

  const defaultConfig = {
    effect: 'random',
    theme: 'hackerman',
    speed: 1.0,
    showLabel: false
  };

  function loadLocalConfig() {
    try {
      const raw = localStorage.getItem(STORAGE_KEY);
      if (raw) return Object.assign({}, defaultConfig, JSON.parse(raw));
    } catch (_) {}
    return Object.assign({}, defaultConfig);
  }

  function saveConfig(cfg) {
    try { localStorage.setItem(STORAGE_KEY, JSON.stringify(cfg)); } catch (_) {}
    if (typeof chrome !== 'undefined' && chrome.storage && chrome.storage.sync) {
      try { chrome.storage.sync.set({ hematiConfig: cfg }); } catch (_) {}
    }
  }

  function populateControls(cfg) {
    selEffect.innerHTML = '';
    for (const key of ['random'].concat(ALL_EFFECTS)) {
      const opt = document.createElement('option');
      opt.value = key;
      opt.textContent = EFFECT_LABELS[key] || key;
      if (key === cfg.effect) opt.selected = true;
      selEffect.appendChild(opt);
    }

    selTheme.innerHTML = '';
    for (const th of THEMES) {
      const opt = document.createElement('option');
      opt.value = th.id;
      opt.textContent = th.name;
      if (th.id === cfg.theme) opt.selected = true;
      selTheme.appendChild(opt);
    }

    selSpeed.value = String(cfg.speed || 1);
    chkLabel.checked = Boolean(cfg.showLabel);
  }

  let wakeLock = null;
  async function requestWakeLock() {
    if (!('wakeLock' in navigator)) return;
    try {
      wakeLock = await navigator.wakeLock.request('screen');
      wakeLock.addEventListener('release', () => { wakeLock = null; });
    } catch (_) {}
  }

  function toggleFullscreen() {
    if (!document.fullscreenElement) {
      document.documentElement.requestFullscreen().catch(() => {});
    } else {
      document.exitFullscreen().catch(() => {});
    }
  }

  function startApp(initialConfig) {
    populateControls(initialConfig);
    const engine = new HematiEngine(canvas, initialConfig);

    window.addEventListener('resize', () => engine.resize());

    // Animation loop.
    let last = performance.now();
    function frame(now) {
      const dt = (now - last) / 1000;
      last = now;
      engine.step(dt);
      requestAnimationFrame(frame);
    }
    requestAnimationFrame(frame);
    requestWakeLock();
    document.addEventListener('visibilitychange', () => {
      if (document.visibilityState === 'visible') requestWakeLock();
    });

    if (exitOnInput) {
      // Native screensaver dismiss behavior when auto-launched by ChromeOS idle extension.
      document.body.classList.add('hide-cursor');
      const startedAt = performance.now();
      let startX = null, startY = null;
      const closeSaver = () => window.close();

      window.addEventListener('keydown', () => {
        if (performance.now() - startedAt > 350) closeSaver();
      });
      window.addEventListener('mousedown', () => {
        if (performance.now() - startedAt > 350) closeSaver();
      });
      window.addEventListener('mousemove', (e) => {
        if (performance.now() - startedAt < 650) return;
        if (startX === null) { startX = e.clientX; startY = e.clientY; return; }
        if (Math.hypot(e.clientX - startX, e.clientY - startY) > 12) closeSaver();
      });
      return;
    }

    // Interactive PWA / manual launch mode with auto-hiding HUD.
    let hideTimer = null;
    function showHUD() {
      hud.classList.add('visible');
      document.body.classList.remove('hide-cursor');
      clearTimeout(hideTimer);
      hideTimer = setTimeout(() => {
        if (!hud.matches(':hover')) {
          hud.classList.remove('visible');
          document.body.classList.add('hide-cursor');
        }
      }, 2800);
    }

    // Brief welcome hint on launch.
    hint.classList.add('visible');
    setTimeout(() => hint.classList.remove('visible'), 3600);
    setTimeout(() => document.body.classList.add('hide-cursor'), 2600);

    window.addEventListener('mousemove', showHUD);
    window.addEventListener('touchstart', showHUD, { passive: true });
    hud.addEventListener('mouseleave', showHUD);

    const onChange = (restart) => {
      const cfg = {
        effect: selEffect.value,
        theme: selTheme.value,
        speed: parseFloat(selSpeed.value) || 1.0,
        showLabel: chkLabel.checked
      };
      saveConfig(cfg);
      engine.setConfig(cfg, restart);
    };

    selEffect.addEventListener('change', () => onChange(true));
    selTheme.addEventListener('change', () => onChange(false));
    selSpeed.addEventListener('change', () => onChange(false));
    chkLabel.addEventListener('change', () => onChange(false));
    btnNext.addEventListener('click', () => engine.startNextEffect());
    btnFull.addEventListener('click', toggleFullscreen);

    document.addEventListener('fullscreenchange', () => {
      btnFull.textContent = document.fullscreenElement ? 'Exit Fullscreen' : 'Fullscreen';
    });

    canvas.addEventListener('dblclick', toggleFullscreen);

    window.addEventListener('keydown', (e) => {
      if (e.target && (e.target.tagName === 'SELECT' || e.target.tagName === 'INPUT')) return;
      if (e.code === 'Space') {
        e.preventDefault();
        engine.startNextEffect();
      } else if (e.key === 'f' || e.key === 'F') {
        toggleFullscreen();
      } else if (e.key === 's' || e.key === 'S') {
        if (hud.classList.contains('visible')) {
          hud.classList.remove('visible');
          document.body.classList.add('hide-cursor');
        } else {
          showHUD();
        }
      }
    });
  }

  // Register offline PWA service worker when served over HTTPS/localhost (not chrome-extension).
  if ('serviceWorker' in navigator && (location.protocol === 'https:' || location.hostname === 'localhost')) {
    navigator.serviceWorker.register('sw.js').catch(() => {});
  }

  if (typeof chrome !== 'undefined' && chrome.storage && chrome.storage.sync) {
    chrome.storage.sync.get(['hematiConfig'], (res) => {
      startApp(Object.assign({}, defaultConfig, res && res.hematiConfig ? res.hematiConfig : loadLocalConfig()));
    });
  } else {
    startApp(loadLocalConfig());
  }
})();
