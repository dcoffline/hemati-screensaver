// Hemati ASCII Screensaver Engine (Canvas 2D, Zero Dependencies)
// Shared by the Chromebook Offline PWA and the Manifest V3 ChromeOS Extension.
(function (global) {
  'use strict';

  const DEFAULT_ART = [
    '   ▄█    █▄       ▄████████   ▄▄▄▄███▄▄▄▄      ▄████████     ███      ▄█',
    '  ███    ███     ███    ███ ▄██▀▀▀███▀▀▀██▄   ███    ███ ▀█████████▄ ███',
    '  ███    ███     ███    █▀  ███   ███   ███   ███    ███    ▀███▀▀██ ███▌',
    ' ▄███▄▄▄▄███▄▄  ▄███▄▄▄     ███   ███   ███   ███    ███     ███   ▀ ███▌',
    '▀▀███▀▀▀▀███▀  ▀▀███▀▀▀     ███   ███   ███ ▀███████████     ███     ███▌',
    '  ███    ███     ███    █▄  ███   ███   ███   ███    ███     ███     ███',
    '  ███    ███     ███    ███ ███   ███   ███   ███    ███     ███     ███',
    '  ███    █▀      ██████████  ▀█   ███   █▀    ███    █▀     ▄████▀   █▀'
  ].join('\n');

  function hex(s) {
    const clean = s.replace('#', '');
    const v = parseInt(clean, 16);
    return [(v >> 16) & 255, (v >> 8) & 255, v & 255];
  }

  function clamp01(v) { return v < 0 ? 0 : (v > 1 ? 1 : v); }

  function lerpColor(a, b, t) {
    const k = clamp01(t);
    return [
      Math.round(a[0] + (b[0] - a[0]) * k),
      Math.round(a[1] + (b[1] - a[1]) * k),
      Math.round(a[2] + (b[2] - a[2]) * k)
    ];
  }

  function gradient(stops, t) {
    if (!stops.length) return [255, 255, 255];
    if (stops.length === 1) return stops[0];
    const u = clamp01(t) * (stops.length - 1);
    const i = Math.floor(u);
    if (i >= stops.length - 1) return stops[stops.length - 1];
    return lerpColor(stops[i], stops[i + 1], u - i);
  }

  function rgbCSS(c) {
    return 'rgb(' + c[0] + ',' + c[1] + ',' + c[2] + ')';
  }

  function easeOutCubic(t) { const u = 1 - clamp01(t); return 1 - u * u * u; }
  function easeInOutCubic(t) {
    const x = clamp01(t);
    return x < 0.5 ? 4 * x * x * x : 1 - Math.pow(-2 * x + 2, 3) / 2;
  }
  function easeOutBack(t) {
    const c1 = 1.70158, c3 = c1 + 1, u = clamp01(t) - 1;
    return 1 + c3 * u * u * u + c1 * u * u;
  }

  const THEMES = [
    {
      id: 'hackerman',
      name: 'Hackerman (Omarchy Theme)',
      bg: hex('#0B0C16'),
      dim: hex('#2D3450'),
      primary: [hex('#82FB9C'), hex('#50F7D4'), hex('#7CF8F7'), hex('#829DD4')],
      accent: hex('#82FB9C'),
      highlight: hex('#DDF7FF'),
      useEffectPalettes: false
    },
    {
      id: 'classic',
      name: 'Omarchy Classic (Per-Effect Colors)',
      bg: hex('#000000'),
      dim: hex('#262A36'),
      primary: [hex('#8A008A'), hex('#00D1FF'), hex('#FFFFFF')],
      accent: hex('#00D1FF'),
      highlight: hex('#FFFFFF'),
      useEffectPalettes: true
    },
    {
      id: 'oled-hackerman',
      name: 'OLED Black + Hackerman',
      bg: hex('#000000'),
      dim: hex('#1D2630'),
      primary: [hex('#50F872'), hex('#50F7D4'), hex('#7CF8F7'), hex('#DDF7FF')],
      accent: hex('#82FB9C'),
      highlight: hex('#FFFFFF'),
      useEffectPalettes: false
    },
    {
      id: 'amber',
      name: 'Amber Phosphor',
      bg: hex('#080604'),
      dim: hex('#3A2510'),
      primary: [hex('#FF7B00'), hex('#FFB000'), hex('#FFE082')],
      accent: hex('#FFB000'),
      highlight: hex('#FFF4CC'),
      useEffectPalettes: false
    },
    {
      id: 'monochrome',
      name: 'Monochrome Ice',
      bg: hex('#000000'),
      dim: hex('#2E3440'),
      primary: [hex('#8FA3BF'), hex('#D8E4F2'), hex('#FFFFFF')],
      accent: hex('#D8E4F2'),
      highlight: hex('#FFFFFF'),
      useEffectPalettes: false
    }
  ];

  const ALL_EFFECTS = [
    'beams', 'matrix', 'decrypt', 'rain', 'fireworks', 'waves', 'burn',
    'slide', 'wipe', 'blackhole', 'spotlights', 'scattered', 'synthgrid', 'rings'
  ];

  const EFFECT_LABELS = {
    random: 'Random (All Effects)',
    beams: 'Beams', matrix: 'Matrix', decrypt: 'Decrypt', rain: 'Rain',
    fireworks: 'Fireworks', waves: 'Waves', burn: 'Burn', slide: 'Slide',
    wipe: 'Wipe', blackhole: 'Blackhole', spotlights: 'Spotlights',
    scattered: 'Scattered', synthgrid: 'Synthgrid', rings: 'Rings'
  };

  function effectFinalGradient(name) {
    switch (name) {
      case 'beams': return [hex('#8A008A'), hex('#00D1FF'), hex('#FFFFFF')];
      case 'matrix': return [hex('#008F11'), hex('#00FF41'), hex('#C8FFCE')];
      case 'decrypt': return [hex('#376CFF'), hex('#00D1FF'), hex('#92F2E8')];
      case 'rain': return [hex('#488BFF'), hex('#57EAF7'), hex('#B2E7DE')];
      case 'fireworks': return [hex('#FFA15C'), hex('#FF5E7E'), hex('#44D492')];
      case 'waves': return [hex('#0077FF'), hex('#00E5FF'), hex('#82FB9C')];
      case 'burn': return [hex('#FF650D'), hex('#FFB000'), hex('#FFF75D')];
      case 'slide': return [hex('#833AB4'), hex('#FD1D1D'), hex('#FCB045')];
      case 'wipe': return [hex('#833AB4'), hex('#FD1D1D'), hex('#FCB045')];
      case 'blackhole': return [hex('#9B5DE5'), hex('#F15BB5'), hex('#00F5D4')];
      case 'spotlights': return [hex('#AB48FF'), hex('#E7B2B2'), hex('#FFFEBD')];
      case 'scattered': return [hex('#F8FFAE'), hex('#43C6AC'), hex('#50F7D4')];
      case 'synthgrid': return [hex('#FF007F'), hex('#B967FF'), hex('#05FFA1')];
      case 'rings': return [hex('#00D1FF'), hex('#82FB9C'), hex('#FFE066')];
      default: return [hex('#82FB9C'), hex('#50F7D4'), hex('#7CF8F7')];
    }
  }

  class CellBuffer {
    constructor(cols, rows) {
      this.cols = Math.max(1, cols);
      this.rows = Math.max(1, rows);
      this.chars = new Array(this.cols * this.rows);
      this.colors = new Array(this.cols * this.rows);
      this.setFlags = new Uint8Array(this.cols * this.rows);
    }
    clear() { this.setFlags.fill(0); }
    set(c, r, ch, fg) {
      if (c < 0 || c >= this.cols || r < 0 || r >= this.rows || !ch || ch === ' ') return;
      const idx = r * this.cols + c;
      this.chars[idx] = ch;
      this.colors[idx] = fg;
      this.setFlags[idx] = 1;
    }
    fade(bg, alpha) {
      const a = clamp01(alpha);
      for (let i = 0; i < this.setFlags.length; i++) {
        if (this.setFlags[i]) this.colors[i] = lerpColor(bg, this.colors[i], a);
      }
    }
  }

  function createEffect(name) {
    switch (name) {
      case 'beams': return {
        name: 'beams',
        init(ctx) {
          this.ctx = ctx; this.t = 0;
          this.litAt = new Float64Array(ctx.glyphs.length).fill(-1);
          this.beams = [];
          for (let r = 0; r < ctx.artH; r++) {
            const odd = r % 2 === 1;
            this.beams.push({
              horiz: true, index: ctx.artStartY + r,
              pos: odd ? ctx.cols + 6 : -6, dir: odd ? -1 : 1,
              speed: ctx.cols * (0.72 + Math.random() * 0.35), delay: r * 0.14
            });
          }
          for (let i = 0; i < 10; i++) {
            const c = ctx.artStartX + Math.floor((i / 9) * Math.max(1, ctx.artW - 1));
            const odd = i % 2 === 1;
            this.beams.push({
              horiz: false, index: c,
              pos: odd ? ctx.rows + 3 : -3, dir: odd ? -1 : 1,
              speed: ctx.rows * (0.95 + Math.random() * 0.4), delay: 0.45 + i * 0.11
            });
          }
        },
        update(dt) {
          this.t += dt;
          for (const b of this.beams) {
            if (this.t < b.delay) continue;
            const prev = b.pos;
            b.pos += b.dir * b.speed * dt;
            const lo = Math.min(prev, b.pos) - 1.5, hi = Math.max(prev, b.pos) + 1.5;
            for (let gi = 0; gi < this.ctx.glyphs.length; gi++) {
              if (this.litAt[gi] >= 0) continue;
              const g = this.ctx.glyphs[gi];
              if (b.horiz && g.row === b.index && g.col >= lo && g.col <= hi) this.litAt[gi] = this.t;
              else if (!b.horiz && Math.abs(g.col - b.index) <= 2 && g.row >= lo && g.row <= hi) this.litAt[gi] = this.t;
            }
          }
          if (this.t > 2.8) {
            for (let gi = 0; gi < this.litAt.length; gi++) if (this.litAt[gi] < 0) this.litAt[gi] = this.t;
          }
          return this.t >= 4.1;
        },
        render(buf) {
          const th = this.ctx.theme;
          const trail = th.useEffectPalettes
            ? [hex('#FFFFFF'), hex('#00D1FF'), hex('#8A008A'), th.bg]
            : [th.highlight, th.accent, hex('#376CFF'), th.bg];
          for (let gi = 0; gi < this.ctx.glyphs.length; gi++) {
            const g = this.ctx.glyphs[gi];
            if (this.litAt[gi] < 0) {
              buf.set(g.col, g.row, g.char, lerpColor(th.bg, th.dim, 0.25));
            } else {
              const age = this.t - this.litAt[gi];
              const fg = age < 0.22 ? lerpColor(th.highlight, th.accent, age / 0.22)
                : age < 0.85 ? lerpColor(th.accent, g.finalCol, (age - 0.22) / 0.63) : g.finalCol;
              buf.set(g.col, g.row, g.char, fg);
            }
          }
          for (const b of this.beams) {
            if (this.t < b.delay) continue;
            for (let s = 0; s < 14; s++) {
              const coord = Math.round(b.pos - b.dir * s);
              const c = gradient(trail, s / 13);
              if (b.horiz) buf.set(coord, b.index, s < 3 ? '━' : '─', c);
              else buf.set(b.index, coord, s < 3 ? '┃' : '│', c);
            }
          }
        }
      };

      case 'matrix': return {
        name: 'matrix',
        chars: '0123456789ABCDEF@#$%&*+-=<>?/|\\',
        init(ctx) {
          this.ctx = ctx; this.t = 0;
          this.lockedAt = new Float64Array(ctx.glyphs.length).fill(-1);
          this.cols = Array.from({ length: ctx.cols }, () => ({
            y: -Math.floor(Math.random() * Math.max(4, ctx.rows / 2)),
            speed: ctx.rows * (0.48 + Math.random() * 0.52),
            len: 5 + Math.floor(Math.random() * Math.max(6, ctx.rows / 2)),
            delay: Math.random() * 0.9,
            glyphs: [],
            seed: Math.floor(Math.random() * 10000)
          }));
          ctx.glyphs.forEach((g, gi) => {
            if (g.col >= 0 && g.col < ctx.cols) this.cols[g.col].glyphs.push(gi);
          });
        },
        update(dt) {
          this.t += dt;
          for (const mc of this.cols) {
            if (this.t < mc.delay) continue;
            mc.y += mc.speed * dt;
            if (this.t < 2.3 && mc.y - mc.len > this.ctx.rows) mc.y = -Math.floor(Math.random() * 5);
            if (this.t >= 0.95) {
              for (const gi of mc.glyphs) {
                if (this.lockedAt[gi] < 0 && mc.y >= this.ctx.glyphs[gi].row) this.lockedAt[gi] = this.t;
              }
            }
          }
          if (this.t > 3.2) {
            for (let gi = 0; gi < this.lockedAt.length; gi++) if (this.lockedAt[gi] < 0) this.lockedAt[gi] = this.t;
          }
          return this.t >= 4.6;
        },
        render(buf) {
          const th = this.ctx.theme;
          const isGreen = th.useEffectPalettes || th.id === 'hackerman' || th.id === 'oled-hackerman';
          const head = isGreen ? hex('#E0FFE8') : th.highlight;
          const mid = isGreen ? hex('#50F872') : th.accent;
          const tail = isGreen ? hex('#114D24') : lerpColor(th.bg, th.accent, 0.25);
          const rainFade = this.t > 2.9 ? 1 - clamp01((this.t - 2.9) / 1.2) : 1;
          const tick = Math.floor(this.t * 14);
          if (rainFade > 0.01) {
            for (let c = 0; c < this.cols.length; c++) {
              const mc = this.cols[c];
              if (this.t < mc.delay) continue;
              const h = Math.floor(mc.y);
              for (let s = 0; s < mc.len; s++) {
                const r = h - s;
                if (r < 0 || r >= buf.rows) continue;
                let col = s === 0 ? head : lerpColor(mid, tail, s / Math.max(1, mc.len - 1));
                col = lerpColor(th.bg, col, rainFade);
                const ch = this.chars[(mc.seed + r * 7 + Math.floor(tick / (1 + (c % 3)))) % this.chars.length];
                buf.set(c, r, ch, col);
              }
            }
          }
          for (let gi = 0; gi < this.ctx.glyphs.length; gi++) {
            if (this.lockedAt[gi] < 0) continue;
            const g = this.ctx.glyphs[gi], age = this.t - this.lockedAt[gi];
            buf.set(g.col, g.row, g.char, age < 0.55 ? lerpColor(head, g.finalCol, easeOutCubic(age / 0.55)) : g.finalCol);
          }
        }
      };

      case 'decrypt': return {
        name: 'decrypt',
        runes: Array.from('░▒▓█▄▀0123456789ABCDEF#$%&@*+=-<>?/'),
        init(ctx) {
          this.ctx = ctx; this.t = 0;
          this.lockTimes = ctx.glyphs.map(g => 1.0 + g.normX * 0.7 + Math.random() * 1.9);
          this.seeds = ctx.glyphs.map(() => Math.floor(Math.random() * 10000));
        },
        update(dt) { this.t += dt; return this.t >= 4.3; },
        render(buf) {
          const th = this.ctx.theme;
          const cipherCol = th.useEffectPalettes ? hex('#7E8799') : hex('#6A6E95');
          const step = Math.floor(this.t * 22);
          const n = Math.max(1, this.ctx.glyphs.length);
          for (let i = 0; i < this.ctx.glyphs.length; i++) {
            const g = this.ctx.glyphs[i], lt = this.lockTimes[i];
            if (this.t < 0.45 && this.t < (i / n) * 0.42) continue;
            if (this.t < lt) {
              const ch = this.runes[(this.seeds[i] + step) % this.runes.length];
              const fg = lt - this.t < 0.16 ? lerpColor(cipherCol, th.accent, 1 - (lt - this.t) / 0.16) : cipherCol;
              buf.set(g.col, g.row, ch, fg);
            } else {
              const age = this.t - lt;
              buf.set(g.col, g.row, g.char, age < 0.45 ? lerpColor(th.highlight, g.finalCol, easeOutCubic(age / 0.45)) : g.finalCol);
            }
          }
        }
      };

      case 'rain': return {
        name: 'rain',
        init(ctx) {
          this.ctx = ctx; this.t = 0;
          const syms = ['o', '.', ',', '|', ':', '*'];
          const pal = (!ctx.theme.useEffectPalettes && ctx.theme.id === 'amber')
            ? [hex('#FF7B00'), hex('#FFB000'), hex('#FFE082')]
            : [hex('#0075DB'), hex('#3F91D9'), hex('#57EAF7'), hex('#82FB9C'), hex('#DDF7FF')];
          let maxEnd = 0;
          this.drops = ctx.glyphs.map(g => {
            const delay = (ctx.artH - 1 - g.artRow) * 0.14 + Math.random() * 1.35;
            const speed = ctx.rows * (0.55 + Math.random() * 0.45);
            maxEnd = Math.max(maxEnd, delay + (g.row + 2) / speed);
            return {
              delay, speed, y: -2, landedAt: -1,
              sym: syms[Math.floor(Math.random() * syms.length)],
              col: pal[Math.floor(Math.random() * pal.length)]
            };
          });
          this.duration = maxEnd + 0.7;
        },
        update(dt) {
          this.t += dt;
          for (let i = 0; i < this.drops.length; i++) {
            const d = this.drops[i];
            if (this.t < d.delay || d.landedAt >= 0) continue;
            d.y += d.speed * dt;
            if (d.y >= this.ctx.glyphs[i].row) { d.y = this.ctx.glyphs[i].row; d.landedAt = this.t; }
          }
          return this.t >= this.duration;
        },
        render(buf) {
          const th = this.ctx.theme;
          for (let i = 0; i < this.drops.length; i++) {
            const d = this.drops[i], g = this.ctx.glyphs[i];
            if (this.t < d.delay) continue;
            if (d.landedAt < 0) {
              const r = Math.round(d.y);
              buf.set(g.col, r, d.sym, d.col);
              buf.set(g.col, r - 1, '|', lerpColor(th.bg, d.col, 0.35));
            } else {
              const age = this.t - d.landedAt;
              buf.set(g.col, g.row, g.char, age < 0.4 ? lerpColor(th.highlight, g.finalCol, easeOutCubic(age / 0.4)) : g.finalCol);
            }
          }
        }
      };

      case 'fireworks': return {
        name: 'fireworks',
        init(ctx) {
          this.ctx = ctx; this.t = 0;
          const n = 6;
          const cols = ctx.theme.id === 'amber'
            ? [hex('#FF7B00'), hex('#FFB000'), hex('#FFE082'), hex('#FFF4CC')]
            : [hex('#82FB9C'), hex('#7CF8F7'), hex('#FFA15C'), hex('#FF5E7E'), hex('#A4FFEC'), hex('#86A7DF')];
          this.shells = Array.from({ length: n }, (_, s) => {
            const bx = ctx.artStartX + ((s + 0.5) / n) * ctx.artW;
            const by = ctx.artStartY + ctx.artH * (0.2 + Math.random() * 0.55);
            const launchAt = s * 0.34;
            return {
              launchAt, burstAt: launchAt + 0.55,
              ox: bx + (Math.random() - 0.5) * 10, bx, by,
              col: cols[s % cols.length], glyphs: [], sx: [], sy: []
            };
          });
          ctx.glyphs.forEach((g, gi) => {
            const s = Math.min(n - 1, Math.floor(g.normX * n));
            const ang = Math.random() * Math.PI * 2, rad = 4 + Math.random() * 10;
            this.shells[s].glyphs.push(gi);
            this.shells[s].sx.push(Math.cos(ang) * rad);
            this.shells[s].sy.push(Math.sin(ang) * rad * 0.55);
          });
          this.duration = (n - 1) * 0.34 + 0.55 + 1.85;
        },
        update(dt) { this.t += dt; return this.t >= this.duration; },
        render(buf) {
          const sparks = ['*', '+', '.', 'o', '░', '▒'];
          const th = this.ctx.theme;
          for (const sh of this.shells) {
            if (this.t < sh.launchAt) continue;
            if (this.t < sh.burstAt) {
              const p = easeOutCubic((this.t - sh.launchAt) / (sh.burstAt - sh.launchAt));
              const x = Math.round(sh.ox + (sh.bx - sh.ox) * p);
              const y = Math.round((buf.rows - 1) + (sh.by - (buf.rows - 1)) * p);
              buf.set(x, y, '█', th.highlight);
              buf.set(x, y + 1, '│', sh.col);
              buf.set(x, y + 2, ':', lerpColor(th.bg, sh.col, 0.45));
              continue;
            }
            const after = this.t - sh.burstAt;
            for (let k = 0; k < sh.glyphs.length; k++) {
              const gi = sh.glyphs[k], g = this.ctx.glyphs[gi];
              if (after < 0.52) {
                const p = easeOutCubic(after / 0.52);
                buf.set(Math.round(sh.bx + sh.sx[k] * p), Math.round(sh.by + sh.sy[k] * p),
                  sparks[(gi + Math.floor(after * 16)) % sparks.length], lerpColor(th.highlight, sh.col, p));
              } else if (after < 1.67) {
                const p = easeInOutCubic((after - 0.52) / 1.15);
                const sx = sh.bx + sh.sx[k], sy = sh.by + sh.sy[k];
                buf.set(Math.round(sx + (g.col - sx) * p), Math.round(sy + (g.row - sy) * p),
                  p < 0.45 ? sparks[gi % sparks.length] : g.char, lerpColor(sh.col, g.finalCol, p));
              } else {
                buf.set(g.col, g.row, g.char, g.finalCol);
              }
            }
          }
        }
      };

      case 'waves': return {
        name: 'waves',
        init(ctx) { this.ctx = ctx; this.t = 0; },
        update(dt) { this.t += dt; return this.t >= 4.2; },
        render(buf) {
          const th = this.ctx.theme;
          const waveCols = (!th.useEffectPalettes && th.id === 'amber')
            ? th.primary : [hex('#376CFF'), hex('#00D1FF'), hex('#82FB9C'), hex('#DDF7FF')];
          const amp = 3.6 * (1 - easeInOutCubic(clamp01((this.t - 1.4) / 2.4)));
          const appear = clamp01(this.t / 0.9);
          const settle = easeInOutCubic(clamp01((this.t - 2.2) / 1.8));
          for (const g of this.ctx.glyphs) {
            if (g.normX > appear * 1.15) continue;
            const ph = g.normX * 11 - this.t * 6.8 + g.normY * 1.4;
            const row = Math.round(g.row + Math.sin(ph) * amp);
            buf.set(g.col, row, g.char, lerpColor(gradient(waveCols, (Math.sin(ph) + 1) * 0.5), g.finalCol, settle));
          }
        }
      };

      case 'burn': return {
        name: 'burn',
        init(ctx) {
          this.ctx = ctx; this.t = 0;
          this.igniteAt = ctx.glyphs.map(g => {
            const dx = (g.normX - 0.5) * 1.4, dy = (g.normY - 0.5) * 0.6;
            return 0.25 + Math.hypot(dx, dy) * 1.35 + Math.random() * 0.45;
          });
        },
        update(dt) { this.t += dt; return this.t >= 4.4; },
        render(buf) {
          const th = this.ctx.theme;
          const burnGrad = [hex('#FFF75D'), hex('#FE650D'), hex('#B81D13'), hex('#510100')];
          const smoke = ['░', '▒', '.', '^'];
          for (let i = 0; i < this.ctx.glyphs.length; i++) {
            const g = this.ctx.glyphs[i], ig = this.igniteAt[i];
            if (this.t < ig) {
              buf.set(g.col, g.row, g.char, lerpColor(th.bg, th.dim, 0.7));
              continue;
            }
            const age = this.t - ig;
            if (age < 1.15) {
              buf.set(g.col, g.row, g.char, gradient(burnGrad, age / 1.15));
              if (age < 0.75 && i % 3 === 0) {
                const sy = g.row - 1 - Math.floor(age * 4.5);
                const sx = g.col + Math.floor(Math.sin(this.t * 8 + i) * 1.2);
                buf.set(sx, sy, smoke[(i + Math.floor(this.t * 12)) % smoke.length], lerpColor(hex('#FE650D'), th.bg, age / 0.75));
              }
            } else if (age < 2.1) {
              buf.set(g.col, g.row, g.char, lerpColor(hex('#FE650D'), g.finalCol, easeOutCubic((age - 1.15) / 0.95)));
            } else {
              buf.set(g.col, g.row, g.char, g.finalCol);
            }
          }
        }
      };

      case 'slide': return {
        name: 'slide',
        init(ctx) { this.ctx = ctx; this.t = 0; },
        update(dt) { this.t += dt; return this.t >= 3.2; },
        render(buf) {
          const th = this.ctx.theme;
          for (const g of this.ctx.glyphs) {
            const delay = g.artRow * 0.14;
            if (this.t < delay) continue;
            const p = easeOutCubic((this.t - delay) / 1.45);
            const startX = g.artRow % 2 === 1 ? buf.cols + this.ctx.artW : -this.ctx.artW;
            const startCol = startX + g.artCol;
            buf.set(Math.round(startCol + (g.col - startCol) * p), g.row, g.char, lerpColor(th.accent, g.finalCol, p));
          }
        }
      };

      case 'wipe': return {
        name: 'wipe',
        init(ctx) { this.ctx = ctx; this.t = 0; },
        update(dt) { this.t += dt; return this.t >= 3.4; },
        render(buf) {
          const th = this.ctx.theme;
          const grad = th.useEffectPalettes
            ? [th.highlight, th.accent, hex('#833AB4'), hex('#FD1D1D'), hex('#FCB045')]
            : [th.highlight].concat(th.primary);
          const front = easeInOutCubic(clamp01(this.t / 2.4)) * 1.45;
          for (const g of this.ctx.glyphs) {
            const delta = front - (g.normX * 0.8 + g.normY * 0.2);
            if (delta <= 0) continue;
            if (delta < 0.35) buf.set(g.col, g.row, g.char, gradient(grad, delta / 0.35));
            else buf.set(g.col, g.row, g.char, lerpColor(grad[grad.length - 1], g.finalCol, clamp01((delta - 0.35) / 0.35)));
          }
        }
      };

      case 'blackhole': return {
        name: 'blackhole',
        init(ctx) {
          this.ctx = ctx; this.t = 0;
          this.cx = ctx.cols / 2; this.cy = ctx.rows / 2;
          const maxR = Math.min(ctx.cols * 0.42, ctx.rows * 0.85);
          this.pts = ctx.glyphs.map(() => ({
            angle: Math.random() * Math.PI * 2,
            dist: maxR * (0.45 + Math.random() * 0.55),
            spin: 2.4 + Math.random() * 2.0
          }));
        },
        update(dt) { this.t += dt; return this.t >= 4.3; },
        render(buf) {
          const th = this.ctx.theme;
          const collapseDur = 1.9, expandDur = 1.9;
          const vortex = th.useEffectPalettes ? hex('#9B5DE5') : th.accent;
          if (this.t < collapseDur + 0.25) {
            const alpha = 1 - clamp01((this.t - collapseDur + 0.2) / 0.45);
            const r = 2.8 + Math.sin(this.t * 10) * 0.4;
            for (let a = 0; a < 24; a++) {
              const ang = (a / 24) * Math.PI * 2 + this.t * 4;
              buf.set(Math.round(this.cx + Math.cos(ang) * r * 2), Math.round(this.cy + Math.sin(ang) * r),
                '░', lerpColor(th.bg, vortex, alpha * 0.7));
            }
          }
          for (let i = 0; i < this.ctx.glyphs.length; i++) {
            const g = this.ctx.glyphs[i], pt = this.pts[i];
            if (this.t < collapseDur) {
              const p = easeInOutCubic(this.t / collapseDur);
              const r = pt.dist * (1 - p * 0.92);
              const ang = pt.angle + pt.spin * this.t * (1 + p * 1.4);
              const ch = p < 0.4 ? '░' : (p < 0.75 ? '▒' : '▓');
              buf.set(Math.round(this.cx + Math.cos(ang) * r), Math.round(this.cy + Math.sin(ang) * r * 0.48),
                ch, lerpColor(vortex, th.highlight, p));
            } else {
              const rawP = (this.t - collapseDur) / expandDur;
              const p = rawP >= 1 ? 1 : easeOutBack(clamp01(rawP));
              buf.set(Math.round(this.cx + (g.col - this.cx) * p), Math.round(this.cy + (g.row - this.cy) * p),
                g.char, lerpColor(th.highlight, g.finalCol, easeOutCubic(clamp01(rawP))));
            }
          }
        }
      };

      case 'spotlights': return {
        name: 'spotlights',
        init(ctx) {
          this.ctx = ctx; this.t = 0;
          this.lights = [
            { fx: 1.4, fy: 1.9, px: Math.random() * 6.28, py: Math.random() * 6.28 },
            { fx: 1.8, fy: 1.3, px: Math.random() * 6.28, py: Math.random() * 6.28 },
            { fx: 1.1, fy: 2.2, px: Math.random() * 6.28, py: Math.random() * 6.28 }
          ];
        },
        update(dt) { this.t += dt; return this.t >= 4.6; },
        render(buf) {
          const th = this.ctx.theme;
          const expandP = easeInOutCubic(clamp01((this.t - 3.1) / 1.1));
          const cx = this.ctx.artStartX + this.ctx.artW / 2;
          const cy = this.ctx.artStartY + this.ctx.artH / 2;
          const pos = this.lights.map(l => {
            const sx = cx + Math.sin(this.t * l.fx + l.px) * this.ctx.artW * 0.44;
            const sy = cy + Math.cos(this.t * l.fy + l.py) * this.ctx.artH * 0.55;
            return [sx + (cx - sx) * expandP, sy + (cy - sy) * expandP];
          });
          const rad = 8.5 + expandP * this.ctx.artW;
          for (const g of this.ctx.glyphs) {
            let best = 0;
            for (const [lx, ly] of pos) {
              const d = Math.hypot((g.col - lx) * 0.55, (g.row - ly) * 1.15);
              if (d < rad) best = Math.max(best, 1 - d / rad);
            }
            const lit = Math.max(Math.max(0.14, easeOutCubic(best)), expandP);
            let fg = lerpColor(th.bg, g.finalCol, lit);
            if (best > 0.72 && expandP < 0.85) fg = lerpColor(fg, th.highlight, (best - 0.72) * 0.7 * (1 - expandP));
            buf.set(g.col, g.row, g.char, fg);
          }
        }
      };

      case 'scattered': return {
        name: 'scattered',
        init(ctx) {
          this.ctx = ctx; this.t = 0;
          let maxEnd = 0;
          this.pts = ctx.glyphs.map(g => {
            const sx = Math.random() * Math.max(1, ctx.cols - 1);
            const sy = Math.random() * Math.max(1, ctx.rows - 1);
            const delay = Math.random() * 0.85;
            const dur = 1.45 + Math.random() * 0.95;
            maxEnd = Math.max(maxEnd, delay + dur);
            return {
              sx, sy,
              cx: (sx + g.col) / 2 + (Math.random() - 0.5) * 16,
              cy: (sy + g.row) / 2 + (Math.random() - 0.5) * 8,
              delay, dur
            };
          });
          this.duration = maxEnd + 0.55;
        },
        update(dt) { this.t += dt; return this.t >= this.duration; },
        render(buf) {
          const th = this.ctx.theme;
          for (let i = 0; i < this.ctx.glyphs.length; i++) {
            const g = this.ctx.glyphs[i], pt = this.pts[i];
            const p = easeInOutCubic(clamp01((this.t - pt.delay) / pt.dur)), u = 1 - p;
            const x = u * u * pt.sx + 2 * u * p * pt.cx + p * p * g.col;
            const y = u * u * pt.sy + 2 * u * p * pt.cy + p * p * g.row;
            buf.set(Math.round(x), Math.round(y), g.char, lerpColor(th.dim, g.finalCol, easeOutCubic(p)));
          }
        }
      };

      case 'synthgrid': return {
        name: 'synthgrid',
        init(ctx) {
          this.ctx = ctx; this.t = 0;
          this.revealAt = ctx.glyphs.map(() => 1.0 + Math.random() * 1.85);
        },
        update(dt) { this.t += dt; return this.t >= 4.2; },
        render(buf) {
          const th = this.ctx.theme;
          const c1 = th.useEffectPalettes ? hex('#FF007F') : th.accent;
          const c2 = th.useEffectPalettes ? hex('#05FFA1') : th.dim;
          const drawP = easeOutCubic(clamp01(this.t / 1.1));
          const fadeP = 1 - easeInOutCubic(clamp01((this.t - 2.4) / 1.25));
          if (fadeP > 0.01) {
            const stepX = Math.max(6, Math.floor(buf.cols / 10)), stepY = Math.max(3, Math.floor(buf.rows / 6));
            const maxC = Math.floor(buf.cols * drawP), maxR = Math.floor(buf.rows * drawP);
            for (let r = 0; r < buf.rows; r += stepY) {
              const col = lerpColor(th.bg, lerpColor(c1, c2, r / Math.max(1, buf.rows)), fadeP * 0.55);
              for (let c = 0; c < maxC; c++) buf.set(c, r, '─', col);
            }
            for (let c = 0; c < buf.cols; c += stepX) {
              const col = lerpColor(th.bg, lerpColor(c2, c1, c / Math.max(1, buf.cols)), fadeP * 0.55);
              for (let r = 0; r < maxR; r++) buf.set(c, r, r % stepY === 0 ? '┼' : '│', col);
            }
          }
          for (let i = 0; i < this.ctx.glyphs.length; i++) {
            if (this.t < this.revealAt[i]) continue;
            const g = this.ctx.glyphs[i], age = this.t - this.revealAt[i];
            buf.set(g.col, g.row, g.char, age < 0.45 ? lerpColor(th.highlight, g.finalCol, easeOutCubic(age / 0.45)) : g.finalCol);
          }
        }
      };

      case 'rings': return {
        name: 'rings',
        init(ctx) {
          this.ctx = ctx; this.t = 0;
          this.cx = ctx.artStartX + ctx.artW / 2;
          this.cy = ctx.artStartY + ctx.artH / 2;
          this.maxDist = Math.hypot(ctx.artW * 0.55, ctx.artH * 1.2);
        },
        update(dt) { this.t += dt; return this.t >= 4.0; },
        render(buf) {
          const th = this.ctx.theme;
          const cols = th.id === 'amber'
            ? [hex('#FFF4CC'), hex('#FFB000'), hex('#FF7B00')]
            : [th.highlight, th.accent, hex('#7CF8F7'), hex('#829DD4')];
          for (let k = 0; k < 3; k++) {
            const rt = this.t - k * 0.55;
            if (rt < 0 || rt > 2.4) continue;
            const rad = easeOutCubic(rt / 2.4) * this.maxDist * 1.25;
            const col = lerpColor(th.bg, cols[k % cols.length], (1 - rt / 2.4) * 0.65);
            const steps = Math.max(48, Math.floor(rad * 6));
            for (let s = 0; s < steps; s++) {
              const ang = (s / steps) * Math.PI * 2;
              buf.set(Math.round(this.cx + Math.cos(ang) * rad), Math.round(this.cy + Math.sin(ang) * rad * 0.48), '░', col);
            }
          }
          const waveR = easeOutCubic(clamp01(this.t / 2.6)) * this.maxDist * 1.15;
          for (const g of this.ctx.glyphs) {
            const dist = Math.hypot(g.col - this.cx, (g.row - this.cy) * 2.08);
            if (dist > waveR) continue;
            const edge = waveR - dist;
            buf.set(g.col, g.row, g.char, edge < 7 ? lerpColor(th.highlight, g.finalCol, edge / 7) : g.finalCol);
          }
        }
      };

      default: return createEffect('beams');
    }
  }

  class HematiEngine {
    constructor(canvas, config) {
      this.canvas = canvas;
      this.ctx2d = canvas.getContext('2d', { alpha: false });
      this.config = Object.assign({
        effect: 'random',
        theme: 'hackerman',
        speed: 1.0,
        showLabel: false
      }, config || {});
      this.parseArt(DEFAULT_ART);
      this.lastEffectIdx = -1;
      this.phase = 'active';
      this.phaseTime = 0;
      this.applyTheme();
      this.resize();
      this.startNextEffect();
    }

    parseArt(raw) {
      const lines = raw.replace(/\r\n/g, '\n').replace(/\n+$/, '').split('\n').map(l => Array.from(l));
      this.artLines = lines;
      this.artH = Math.max(1, lines.length);
      this.artW = Math.max(1, ...lines.map(l => l.length));
    }

    applyTheme() {
      this.theme = THEMES.find(t => t.id === this.config.theme) || THEMES[0];
    }

    setConfig(partial, restart) {
      Object.assign(this.config, partial);
      this.applyTheme();
      if (restart) this.startNextEffect();
      else this.reinitCurrent();
    }

    resize() {
      const dpr = Math.min(window.devicePixelRatio || 1, 2);
      const cssW = Math.max(16, this.canvas.clientWidth || window.innerWidth);
      const cssH = Math.max(16, this.canvas.clientHeight || window.innerHeight);
      const pixW = Math.floor(cssW * dpr);
      const pixH = Math.floor(cssH * dpr);
      if (this.canvas.width !== pixW || this.canvas.height !== pixH) {
        this.canvas.width = pixW;
        this.canvas.height = pixH;
      }
      this.pixW = pixW;
      this.pixH = pixH;

      const targetCols = cssW < 380 ? (this.artW + 4) : Math.round(this.artW / 0.62);
      let cw = Math.max(1, Math.floor(pixW / targetCols));
      let ch = cw * 2;
      const minRows = cssW < 380 ? this.artH + 2 : this.artH + 4;
      while (cw > 1 && Math.floor(pixH / ch) < minRows) { cw--; ch = cw * 2; }
      while (cw > 1 && Math.floor(pixW / cw) < this.artW + 2) { cw--; ch = cw * 2; }

      this.cellW = cw;
      this.cellH = ch;
      this.cols = Math.max(this.artW, Math.floor(pixW / cw));
      this.rows = Math.max(this.artH, Math.floor(pixH / ch));
      this.offX = Math.max(0, Math.floor((pixW - this.cols * cw) / 2));
      this.offY = Math.max(0, Math.floor((pixH - this.rows * ch) / 2));
      this.artStartX = Math.max(0, Math.floor((this.cols - this.artW) / 2));
      this.artStartY = Math.max(0, Math.floor((this.rows - this.artH) / 2));
      this.buffer = new CellBuffer(this.cols, this.rows);
      if (this.current) this.reinitCurrent();
    }

    buildGlyphs(stops) {
      const out = [];
      for (let r = 0; r < this.artLines.length; r++) {
        const line = this.artLines[r];
        for (let c = 0; c < line.length; c++) {
          const ch = line[c];
          if (ch === ' ' || ch === '\t') continue;
          const nx = this.artW > 1 ? c / (this.artW - 1) : 0;
          const ny = this.artH > 1 ? r / (this.artH - 1) : 0;
          out.push({
            char: ch, artCol: c, artRow: r,
            col: this.artStartX + c, row: this.artStartY + r,
            normX: nx, normY: ny,
            finalCol: gradient(stops, clamp01(nx * 0.78 + ny * 0.22))
          });
        }
      }
      this.glyphs = out;
    }

    pickEffectName() {
      const want = (this.config.effect || 'random').toLowerCase();
      if (ALL_EFFECTS.includes(want)) return want;
      let idx = Math.floor(Math.random() * ALL_EFFECTS.length);
      if (ALL_EFFECTS.length > 1 && idx === this.lastEffectIdx) {
        idx = (idx + 1 + Math.floor(Math.random() * (ALL_EFFECTS.length - 1))) % ALL_EFFECTS.length;
      }
      this.lastEffectIdx = idx;
      return ALL_EFFECTS[idx];
    }

    startNextEffect() {
      this.current = createEffect(this.pickEffectName());
      this.reinitCurrent();
      this.phase = 'active';
      this.phaseTime = 0;
    }

    reinitCurrent() {
      const stops = this.theme.useEffectPalettes ? effectFinalGradient(this.current.name) : this.theme.primary;
      this.buildGlyphs(stops);
      this.current.init({
        cols: this.cols, rows: this.rows,
        artStartX: this.artStartX, artStartY: this.artStartY,
        artW: this.artW, artH: this.artH,
        glyphs: this.glyphs, theme: this.theme
      });
    }

    step(dt) {
      dt = Math.min(0.1, Math.max(0, dt));
      const spd = Math.max(0.2, Number(this.config.speed) || 1.0);
      this.buffer.clear();
      if (this.phase === 'active') {
        const done = this.current.update(dt * spd);
        this.current.render(this.buffer);
        if (done) { this.phase = 'hold'; this.phaseTime = 0; }
      } else if (this.phase === 'hold') {
        this.phaseTime += dt;
        this.renderShimmer(this.phaseTime);
        if (this.phaseTime >= 3.2) { this.phase = 'fadeOut'; this.phaseTime = 0; }
      } else {
        this.phaseTime += dt;
        this.renderShimmer(3.2 + this.phaseTime);
        this.buffer.fade(this.theme.bg, 1 - easeInOutCubic(this.phaseTime / 0.65));
        if (this.phaseTime >= 0.65) this.startNextEffect();
      }
      if (this.config.showLabel && this.cols >= 40 && this.rows >= 16) {
        const lbl = this.current.name;
        const startC = this.cols - lbl.length - 2, r = this.rows - 2;
        const fg = lerpColor(this.theme.bg, this.theme.dim, 0.9);
        for (let i = 0; i < lbl.length; i++) this.buffer.set(startC + i, r, lbl[i], fg);
      }
      this.draw();
    }

    renderShimmer(t) {
      const wavePos = ((t * 0.55) % 1.8) - 0.4;
      for (const g of this.glyphs) {
        const d = Math.abs(g.normX - wavePos);
        let fg = g.finalCol;
        if (d < 0.14) fg = lerpColor(fg, this.theme.highlight, (1 - d / 0.14) * 0.28);
        this.buffer.set(g.col, g.row, g.char, fg);
      }
    }

    draw() {
      const g = this.ctx2d;
      const cw = this.cellW, ch = this.cellH;
      const halfW = Math.max(1, Math.floor(cw / 2));
      const halfH = Math.max(1, Math.floor(ch / 2));
      const bg = this.theme.bg;

      g.fillStyle = rgbCSS(bg);
      g.fillRect(0, 0, this.pixW, this.pixH);

      g.font = Math.max(8, Math.floor(ch * 0.8)) + 'px "Cascadia Mono", "JetBrains Mono", "Roboto Mono", ui-monospace, monospace';
      g.textBaseline = 'top';
      g.textAlign = 'center';

      const buf = this.buffer;
      for (let r = 0; r < buf.rows; r++) {
        const y0 = this.offY + r * ch;
        const rowOff = r * buf.cols;
        for (let c = 0; c < buf.cols; c++) {
          const idx = rowOff + c;
          if (!buf.setFlags[idx]) continue;
          const chGlyph = buf.chars[idx];
          const fg = buf.colors[idx];
          const x0 = this.offX + c * cw;

          switch (chGlyph) {
            case '█': g.fillStyle = rgbCSS(fg); g.fillRect(x0, y0, cw, ch); break;
            case '▀': g.fillStyle = rgbCSS(fg); g.fillRect(x0, y0, cw, halfH); break;
            case '▄': g.fillStyle = rgbCSS(fg); g.fillRect(x0, y0 + halfH, cw, ch - halfH); break;
            case '▌': g.fillStyle = rgbCSS(fg); g.fillRect(x0, y0, halfW, ch); break;
            case '▐': g.fillStyle = rgbCSS(fg); g.fillRect(x0 + halfW, y0, cw - halfW, ch); break;
            case '░': g.fillStyle = rgbCSS(lerpColor(bg, fg, 0.28)); g.fillRect(x0, y0, cw, ch); break;
            case '▒': g.fillStyle = rgbCSS(lerpColor(bg, fg, 0.55)); g.fillRect(x0, y0, cw, ch); break;
            case '▓': g.fillStyle = rgbCSS(lerpColor(bg, fg, 0.80)); g.fillRect(x0, y0, cw, ch); break;
            case '─': {
              const th = Math.max(1, Math.floor(ch / 10));
              g.fillStyle = rgbCSS(fg); g.fillRect(x0, y0 + Math.floor((ch - th) / 2), cw, th); break;
            }
            case '━': {
              const th = Math.max(2, Math.floor(ch / 5));
              g.fillStyle = rgbCSS(fg); g.fillRect(x0, y0 + Math.floor((ch - th) / 2), cw, th); break;
            }
            case '│': {
              const th = Math.max(1, Math.floor(cw / 6));
              g.fillStyle = rgbCSS(fg); g.fillRect(x0 + Math.floor((cw - th) / 2), y0, th, ch); break;
            }
            case '┃': {
              const th = Math.max(2, Math.floor(cw / 3));
              g.fillStyle = rgbCSS(fg); g.fillRect(x0 + Math.floor((cw - th) / 2), y0, th, ch); break;
            }
            case '┼': {
              const thH = Math.max(1, Math.floor(ch / 10)), thV = Math.max(1, Math.floor(cw / 6));
              g.fillStyle = rgbCSS(fg);
              g.fillRect(x0, y0 + Math.floor((ch - thH) / 2), cw, thH);
              g.fillRect(x0 + Math.floor((cw - thV) / 2), y0, thV, ch);
              break;
            }
            default:
              g.fillStyle = rgbCSS(fg);
              if (cw >= 5) g.fillText(chGlyph, x0 + cw / 2, y0 + Math.floor(ch * 0.1));
              else g.fillRect(x0, y0 + Math.floor(ch * 0.25), Math.max(1, cw), Math.max(1, Math.floor(ch * 0.5)));
          }
        }
      }
    }
  }

  global.HematiScreensaver = {
    THEMES,
    ALL_EFFECTS,
    EFFECT_LABELS,
    HematiEngine
  };
})(window);
