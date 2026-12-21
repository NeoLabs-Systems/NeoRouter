/* NeoRouter landing page. Uses anime.js v4 (MIT) for tweens, timelines, text splitting and SVG drawing. */
(function () {
  'use strict';
  const A = window.anime;
  if (!A) {
    document.documentElement.classList.add('rm');
    document.querySelectorAll('[data-odo]').forEach((el) => { el.textContent = el.dataset.odo; });
    return;
  }
  const E = A.eases;
  const $ = (s, r = document) => r.querySelector(s);
  const $$ = (s, r = document) => Array.from(r.querySelectorAll(s));
  const clamp = (v, a, b) => Math.min(b, Math.max(a, v));
  const lerp = (a, b, t) => a + (b - a) * t;
  // progress of p inside [a, b], optionally eased
  const seg = (p, a, b, ease) => { const t = clamp((p - a) / (b - a), 0, 1); return ease ? ease(t) : t; };
  const reduced = matchMedia('(prefers-reduced-motion: reduce)').matches;
  if (reduced) document.documentElement.classList.add('rm');

  /* ---------- colour scheme: the canvas reads the same tokens as the CSS ---------- */
  const lightMq = matchMedia('(prefers-color-scheme: light)');
  const T = {};
  function readTheme() {
    const cs = getComputedStyle(document.documentElement);
    const v = (n) => cs.getPropertyValue(n).trim();
    T.light = lightMq.matches;
    T.bgRgb = v('--bg-rgb').split(/\s+/).join(',');
    T.inkRgb = v('--ink-rgb').split(/\s+/).join(',');
    T.goldRgb = v('--gold-rgb').split(/\s+/).join(',');
    T.ink = v('--ink'); T.gold = v('--gold'); T.rust = v('--rust');
  }
  readTheme();

  /* ---------- install command ---------- */
  const copyBtn = $('#copy');
  copyBtn.addEventListener('click', async () => {
    try { await navigator.clipboard.writeText($('#cmd').textContent); copyBtn.textContent = 'Copied'; }
    catch (e) { getSelection().selectAllChildren($('#cmd')); copyBtn.textContent = 'Selected'; }
    setTimeout(() => { copyBtn.textContent = 'Copy'; }, 1800);
  });

  /* ---------- helpers for paths ---------- */
  function trail(lit, path) {
    lit.setAttribute('d', path.getAttribute('d'));
    const len = path.getTotalLength();
    const segLen = Math.min(90, len * .45);
    lit.style.strokeDasharray = segLen + ' ' + (len * 4);
    return (t) => { lit.style.strokeDashoffset = segLen - t * len; };
  }
  function placeOn(path, dot, t) {
    const pt = path.getPointAtLength(clamp(t, 0, 1) * path.getTotalLength());
    dot.setAttribute('cx', pt.x); dot.setAttribute('cy', pt.y);
  }
  function progressOf(el) {
    const r = el.getBoundingClientRect();
    const total = r.height - innerHeight;
    return total > 0 ? clamp(-r.top / total, 0, 1) : 1;
  }

  /* =============== HERO: live request traffic through the mark =============== */
  const PROVS = ['Groq', 'Google', 'Mistral', 'OpenRouter', 'Cerebras', 'DeepSeek'];
  const APPS = ['Chat app', 'Code editor', 'Writing tool', 'Automations'];
  const APP_Y = [.2, .3, .4, .5], PROV_Y = [.18, .27, .36, .45, .54, .63];
  const hero = { cur: 0, scale: 1, speed: 0, mx: -9999, my: -9999, hasMouse: false, dial: 0, tiltX: 0, tiltY: 0 };
  const flowCv = $('#flow'), fx = flowCv.getContext('2d');
  const mark = $('#mark');
  let W = 0, H = 0, CX = 0, CY = 0, R = 100;
  const parts = [];
  const flash = new Array(6).fill(0), appFlash = new Array(4).fill(0);
  const busy = new Array(6).fill(0); // seconds a provider stays busy

  function layout() {
    const dpr = Math.min(devicePixelRatio || 1, 2);
    W = innerWidth; H = innerHeight;
    flowCv.width = W * dpr; flowCv.height = H * dpr;
    fx.setTransform(dpr, 0, 0, dpr, 0, 0);
    R = W < 700 ? W * .14 : Math.min(W * .095, H * .15);
    CX = W / 2; CY = H * (W < 900 ? .26 : .38);
    mark.style.setProperty('--ms', (R * 240 / 92) + 'px');
    fx.fillStyle = `rgb(${T.bgRgb})`; fx.fillRect(0, 0, W, H);
  }
  function spawn(q, initial, sx, sy) {
    q.lane = Math.floor(Math.random() * 4);
    q.prov = Math.floor(Math.random() * 6);
    q.gold = Math.random() < .14;
    q.j = Math.random() - .5;
    q.a0 = Math.PI + (Math.random() - .5) * 1.7;
    q.a1 = (Math.random() - .5) * 1.5;
    q.cw = Math.random() < .5;
    q.v = .22 + Math.random() * .22;
    q.seg = initial ? Math.floor(Math.random() * 3) : 0;
    q.t = initial ? Math.random() : 0;
    q.sx = sx; q.sy = sy; // a request sent with a click starts at the cursor
    q.px = null;
    return q;
  }
  const bez = (a, b, c, d, t) => { const u = 1 - t; return u * u * u * a + 3 * u * u * t * b + 3 * u * t * t * c + t * t * t * d; };
  function sweep(q) {
    let d = q.a1 - q.a0;
    if (q.cw) { while (d < 0) d += Math.PI * 2; } else { while (d > 0) d -= Math.PI * 2; }
    return d;
  }
  function posOf(q) {
    const rr = R * hero.scale * (1.32 + q.j * .16);
    const t = q.t;
    let x, y;
    if (q.seg === 0) {
      const ex = CX + Math.cos(q.a0) * rr, ey = CY + Math.sin(q.a0) * rr;
      if (q.sx !== undefined) {
        x = bez(q.sx, lerp(q.sx, ex, .4), CX - rr * 1.6, ex, t); y = bez(q.sy, q.sy, CY + Math.sin(q.a0) * rr * 1.2, ey, t);
      } else {
        const y0 = H * APP_Y[q.lane] + q.j * 24;
        x = bez(-40, W * .2, CX - rr * 1.9, ex, t); y = bez(y0, y0, CY + Math.sin(q.a0) * rr * 1.25, ey, t);
      }
    } else if (q.seg === 1) {
      const a = q.a0 + sweep(q) * E.inOutSine(t);
      x = CX + Math.cos(a) * rr; y = CY + Math.sin(a) * rr;
    } else {
      const y1 = H * PROV_Y[q.prov] + q.j * 14;
      const sx = CX + Math.cos(q.a1) * rr, sy = CY + Math.sin(q.a1) * rr;
      x = bez(sx, CX + rr * 1.9, W * .8, W + 40, t); y = bez(sy, CY + Math.sin(q.a1) * rr * 1.25, y1, y1, t);
    }
    // the cursor parts the stream
    const dx = x - hero.mx, dy = y - hero.my, dd = Math.hypot(dx, dy);
    if (dd < 150 && dd > .01) { const f = Math.pow(1 - dd / 150, 2) * 34; x += dx / dd * f; y += dy / dd * f; }
    return [x, y];
  }
  const segDur = (q) => (q.seg === 1 ? Math.abs(sweep(q)) * .32 / q.v + .2 : 1 / q.v);
  function reroute(q) {
    // the provider went busy: take the next free one, and show it as a rerouted (gold) request
    let p = q.prov;
    for (let k = 1; k <= 6; k++) { const n = (q.prov + k) % 6; if (busy[n] <= 0) { p = n; break; } }
    q.prov = p; q.gold = true;
  }
  let busyClock = 3;
  function stepFlow(dt) {
    // now and then a provider is rate-limited for a moment
    busyClock -= dt;
    if (busyClock <= 0) { busy[Math.floor(Math.random() * 6)] = 2.6; busyClock = 3.5 + Math.random() * 2; }
    for (let i = 0; i < 6; i++) busy[i] = Math.max(0, busy[i] - dt);

    const sp = hero.speed * (1 + hero.cur * 5);
    fx.globalCompositeOperation = 'source-over';
    fx.fillStyle = `rgba(${T.bgRgb},${(T.light ? .09 : .06) + hero.cur * .12})`;
    fx.fillRect(0, 0, W, H);
    fx.globalCompositeOperation = T.light ? 'source-over' : 'lighter';
    const ink = new Path2D(), gold = new Path2D();
    for (const q of parts) {
      q.t += dt * sp / segDur(q);
      if (q.t >= 1) {
        q.t -= 1; q.seg += 1;
        if (q.seg === 1 && q.sx === undefined) appFlash[q.lane] = 1;
        if (q.seg === 2 && busy[q.prov] > 0) reroute(q);
        if (q.seg === 3) { if (q.gold) flash[q.prov] = 1; spawn(q, false); }
      }
      const [x, y] = posOf(q);
      if (q.px !== null) { const pth = q.gold ? gold : ink; pth.moveTo(q.px, q.py); pth.lineTo(x, y); }
      q.px = x; q.py = y;
    }
    fx.lineCap = 'round';
    fx.lineWidth = 1.2; fx.strokeStyle = `rgba(${T.inkRgb},${T.light ? .2 : .3})`; fx.stroke(ink);
    fx.lineWidth = 2; fx.strokeStyle = `rgba(${T.goldRgb},${T.light ? .85 : .8})`; fx.stroke(gold);

    // endpoints: apps on the left, providers on the right
    fx.globalCompositeOperation = 'source-over';
    const la = W < 900 ? 0 : 1 - seg(hero.cur, 0, .25);
    if (la > 0) {
      fx.font = '500 12px "Geist Mono", ui-monospace, monospace';
      fx.textBaseline = 'middle';
      fx.textAlign = 'left';
      APPS.forEach((n, i) => {
        appFlash[i] *= .94;
        fx.globalAlpha = la * (.45 + appFlash[i] * .55);
        fx.fillStyle = T.ink;
        fx.fillText(n, 28, H * APP_Y[i] - 26);
      });
      fx.textAlign = 'right';
      PROVS.forEach((n, i) => {
        flash[i] *= .95;
        const y = H * PROV_Y[i] - 20;
        if (busy[i] > 0) {
          fx.globalAlpha = la * Math.min(1, busy[i] * 2);
          fx.fillStyle = T.rust;
          fx.fillText(n + '  busy', W - 28, y);
        } else {
          fx.globalAlpha = la * (.45 + flash[i] * .55);
          fx.fillStyle = flash[i] > .2 ? T.gold : T.ink;
          fx.fillText(n, W - 28, y);
        }
      });
      fx.globalAlpha = 1;
    }
  }

  // click into the stream: send a burst of requests from the cursor
  flowCv.addEventListener('pointerdown', (e) => {
    if (hero.cur > .1) return;
    for (let i = 0; i < 14; i++) {
      const q = parts[Math.floor(Math.random() * parts.length)];
      spawn(q, false, e.clientX + (Math.random() - .5) * 16, e.clientY + (Math.random() - .5) * 16);
      q.gold = true; q.v = .5 + Math.random() * .25;
    }
    A.animate('#core', { scale: [1, 1.3, 1], duration: 600, ease: 'outElastic(1, .5)' });
  });

  function intro() {
    const split = A.splitText('#h1', { chars: { wrap: 'clip' } });
    const sp = { v: 0 };
    A.createTimeline({ defaults: { ease: 'outExpo' } })
      .add('#ring-in', { rotate: [-260, 0], scale: [.3, 1], opacity: [0, 1], duration: 1600 }, 0)
      .add('#dial', { rotate: [220, 0], scale: [.4, 1], opacity: [0, 1], duration: 1900 }, 100)
      .add('#core', { scale: [0, 1], duration: 1000, ease: 'outBack(2)' }, 500)
      .add('#orb', { scale: [0, 1], duration: 800, ease: 'outBack(3)' }, 1200)
      .add(sp, { v: 1, duration: 2600, ease: 'inOutQuad', onUpdate: () => { hero.speed = sp.v; } }, 300)
      .add(split.chars, { y: ['115%', '0%'], rotate: [6, 0], duration: 1200, delay: A.stagger(18) }, 450)
      .add('.intro-fade', { opacity: [0, 1], y: [18, 0], duration: 1100, delay: A.stagger(90) }, 900)
      .call(() => split.chars.forEach((c) => { c.parentElement.style.overflow = 'visible'; }), 2600); // unclip descenders without reflowing the line
  }

  // the mark follows the cursor: the gold dot points at it and the mark tilts
  addEventListener('pointermove', (e) => {
    if (e.pointerType !== 'mouse') return;
    hero.mx = e.clientX; hero.my = e.clientY; hero.hasMouse = true;
  }, { passive: true });
  document.addEventListener('pointerleave', () => { hero.mx = hero.my = -9999; hero.hasMouse = false; });

  const heroEl = $('#hero'), heroUI = $('#hero-ui'), veil = $('#veil');
  const ringIn = $('#ring-in'), dialEl = $('#dial'), coreEl = $('#core');
  let spinT = 0;
  function renderHero(dt) {
    hero.cur += (progressOf(heroEl) - hero.cur) * .12;
    const p = hero.cur;
    hero.scale = 1 + Math.pow(seg(p, .04, 1), 2.3) * 15;
    spinT += dt;
    let target = hero.hasMouse ? Math.atan2(hero.my - CY, hero.mx - CX) * 180 / Math.PI + 90 : Math.sin(spinT * .35) * 70 + 40;
    while (target - hero.dial > 180) target -= 360;
    while (target - hero.dial < -180) target += 360;
    hero.dial += (target - hero.dial) * .06;
    const tx = hero.hasMouse ? (hero.my - CY) / H * -14 : 0, ty = hero.hasMouse ? (hero.mx - CX) / W * 14 : 0;
    hero.tiltX += (tx - hero.tiltX) * .06; hero.tiltY += (ty - hero.tiltY) * .06;
    if (hero.speed > .98) {
      dialEl.style.transform = `rotate(${hero.dial + p * 200}deg)`;
      ringIn.style.transform = `rotate(${-spinT * 14 - p * 260}deg)`;
      coreEl.style.opacity = String(1 - seg(p, .08, .3));
    }
    mark.style.transform = `rotateX(${hero.tiltX}deg) rotateY(${hero.tiltY}deg) scale(${hero.scale})`;
    const u = seg(p, 0, .28);
    heroUI.style.opacity = String(1 - u);
    heroUI.style.transform = `translateY(${-u * 120}px)`;
    heroUI.style.filter = u > 0 ? `blur(${u * 8}px)` : 'none';
    veil.style.opacity = String(seg(p, .82, 1));
  }

  /* =============== SCROLL SCENES =============== */
  const scenes = $$('[data-scene]').map((el) => ({ el, name: el.dataset.scene, cur: 0, last: -1, caps: $$('.caps li', el), bar: $('[data-bar]', el) }));
  function caps(s, p, cuts) {
    let idx = 0; cuts.forEach((c, i) => { if (p >= c) idx = i + 1; });
    s.caps.forEach((li, i) => li.classList.toggle('on', i === Math.min(idx, s.caps.length - 1)));
    if (s.bar) s.bar.style.transform = 'scaleX(' + p + ')';
  }

  /* ---- one key ---- */
  const kcs = $$('#keys-stage .kc');
  const scatter = [[-190, -190, -9], [170, -150, 7], [-230, 30, -4], [200, 60, 10], [-120, 190, 6], [150, 200, -8]];
  const chips = $$('#keys-stage [data-chip]');
  const wires = $$('#keys-stage [data-wire]');
  const nk = $('#nk');
  function renderKeys(p, s) {
    caps(s, p, [.36, .62]);
    kcs.forEach((el, i) => {
      const [sx, sy, sr] = scatter[i];
      const a = seg(p, .02 + i * .015, .32 + i * .015, E.inOutCubic);
      let y = lerp(sy, (i - 2.5) * 66, a);
      const b = seg(p, .4 + i * .025, .58 + i * .02, E.inOutQuart);
      y = lerp(y, 0, b);
      el.style.transform = `translate(${lerp(sx, 0, a)}px,${y}px) rotate(${lerp(sr, 0, a)}deg) scale(${lerp(1, .86, b)})`;
      el.style.opacity = String(1 - seg(p, .5 + i * .02, .62 + i * .02));
    });
    const c = seg(p, .56, .7, E.outExpo);
    nk.style.opacity = c;
    nk.style.transform = `scale(${lerp(.7, 1, c)})`;
    chips.forEach((ch, i) => {
      const d = seg(p, .7 + i * .035, .86 + i * .025, E.outExpo);
      ch.style.opacity = d;
      ch.style.transform = `translate(calc(-50% + ${lerp(0, +ch.dataset.x, d)}px), calc(-50% + ${lerp(0, +ch.dataset.y, d)}px)) scale(${lerp(.6, 1, d)})`;
    });
    wires.forEach((w, i) => {
      w.style.opacity = seg(p, .76 + i * .035, .95, E.outCubic);
      w.style.strokeDashoffset = String(-p * 400);
    });
  }

  /* ---- fallback ---- */
  const fbp0 = $('#fb-p0'), fbp1 = $('#fb-p1'), fbDot = $('#fb-dot');
  const fbTr0 = trail($('#fb-lit0'), fbp0), fbTr1 = trail($('#fb-lit1'), fbp1);
  const fbN0 = $('#fb-n0'), fbN1 = $('#fb-n1');
  const QUESTION = 'Why does this test fail only on CI?';
  const ANSWER = 'CI runs in UTC. Your test builds a date in local time, so it breaks after 23:00. Pass a fixed time zone to the date helper.';
  const fbAng = (y) => Math.atan2(y - 240, 416) * 180 / Math.PI + 90;
  function renderFb(p, s) {
    caps(s, p, [.32, .72]);
    const q = seg(p, 0, .12, E.outCubic);
    $('#fb-q').style.opacity = q; $('#fb-q').style.transform = `translateY(${lerp(14, 0, q)}px)`;
    $('#fb-qt').textContent = QUESTION.slice(0, Math.round(seg(p, .02, .14) * QUESTION.length));
    const go = seg(p, .14, .32, E.inOutCubic);
    const back = seg(p, .42, .52, E.inOutQuad);
    const go2 = seg(p, .56, .74, E.inOutCubic);
    let dial = lerp(0, fbAng(110), seg(p, .1, .16, E.outExpo));
    dial = lerp(dial, fbAng(240), seg(p, .52, .58, E.outExpo));
    $('#fb-dial').style.transform = `rotate(${dial}deg)`;
    if (p < .52) {
      placeOn(fbp0, fbDot, go - back); fbTr0(go - back); fbTr1(-1);
      fbDot.style.opacity = (go > 0 && back < 1) ? 1 : 0;
    } else {
      placeOn(fbp1, fbDot, go2); fbTr1(go2); fbTr0(-1);
      fbDot.style.opacity = go2 > 0 ? 1 - seg(p, .8, .86) : 0;
    }
    const isBusy = p > .32;
    const shake = p > .32 && p < .42 ? Math.sin(p * 900) * 4 * (1 - seg(p, .32, .42)) : 0;
    fbN0.style.transform = `translateX(${shake}px)`;
    fbN0.classList.toggle('busy', isBusy); fbp0.classList.toggle('busy', isBusy);
    $('#fb-t0').textContent = isBusy ? 'busy · rate limited' : (go > .2 ? 'sending…' : 'ready');
    const ok = p > .74;
    fbN1.classList.toggle('ok', ok); fbp1.classList.toggle('ok', ok);
    $('#fb-t1').textContent = ok ? 'answered · 0.7 s' : (go2 > .1 ? 'sending…' : 'ready');
    const an = seg(p, .76, .84, E.outExpo);
    $('#fb-a').style.opacity = an; $('#fb-a').style.transform = `translateY(${lerp(18, 0, an)}px)`;
    $('#fb-at').textContent = ANSWER.slice(0, Math.round(seg(p, .78, .97) * ANSWER.length));
  }

  /* ---- privacy shield ---- */
  const words = $$('#msg .w');
  const s1 = $('#s1'), s2 = $('#s2');
  const ORIG = [s1.textContent, s2.textContent], MASK = ['[LASTNAME_1].', '[IBAN_1].'];
  const GLYPHS = '#%&*+=<>?/\\[]_ABCDEFGHJKLMNPRSTUVWXYZ0123456789';
  function scramble(from, to, t, seed) {
    if (t <= 0) return from; if (t >= 1) return to;
    const n = Math.max(from.length, to.length); let out = '';
    for (let i = 0; i < n; i++) out += i / n < t * 1.2 - .2 ? (to[i] || '') : GLYPHS[(i * 7 + seed + Math.floor(t * 40)) % GLYPHS.length];
    return out;
  }
  function renderSh(p, s) {
    caps(s, p, [.42, .7]);
    const inn = seg(p, 0, .12, E.outCubic);
    const u = seg(p, .14, .26, E.inOutCubic);
    const m = seg(p, .26, .4);
    [s1, s2].forEach((el, i) => {
      el.style.setProperty('--u', m >= 1 ? 0 : u);
      el.textContent = scramble(ORIG[i], MASK[i], m, i * 13);
      el.classList.toggle('masked', m >= 1);
    });
    const hop = seg(p, .44, .56, E.outExpo);
    $('#hop').style.opacity = hop * (1 - seg(p, .66, .76));
    $('#hop').style.transform = `translateX(${lerp(-20, 0, hop)}px)`;
    words.forEach((w, i) => {
      const enter = seg(inn, i * .05, .5 + i * .05, E.outCubic);
      const d = seg(p, .62 + i * .012, .74 + i * .012, E.inCubic);
      w.style.opacity = String(enter * (1 - d));
      w.style.transform = `translateY(${lerp(16, 0, enter) - d * 46}px)`;
      w.style.filter = d > 0 ? `blur(${d * 8}px)` : 'none';
    });
    const mt = seg(p, .76, .9, E.outExpo);
    $('#meta').style.opacity = mt; $('#meta').style.transform = `translateY(${lerp(-60, 0, mt)}px)`;
    $('#forgot').style.opacity = seg(p, .86, .95);
  }
  /* ---- intro statement: words light up as you scroll ---- */
  const sayEl = $('#say'), sayActions = $('#say-actions'), introEl = $('#intro');
  const sayWords = [];
  (function wrap(node) {
    Array.from(node.childNodes).forEach((n) => {
      if (n.nodeType !== 3) { wrap(n); return; }
      const f = document.createDocumentFragment();
      n.textContent.split(/(\s+)/).forEach((t) => {
        if (!t.trim()) { f.append(t); return; }
        const w = document.createElement('span'); w.textContent = t; sayWords.push(w); f.append(w);
      });
      n.replaceWith(f);
    });
  })(sayEl);
  function renderSay(p) {
    sayWords.forEach((w, i) => { const a = .12 + i / sayWords.length * .5; w.style.opacity = lerp(.14, 1, seg(p, a, a + .06)); });
    const b = seg(p, .64, .74, E.outCubic);
    sayActions.style.opacity = b;
    sayActions.style.transform = `translateY(${lerp(16, 0, b)}px)`;
    sayActions.style.visibility = b > 0 ? 'visible' : 'hidden';
  }
  // starts while the section is still sliding in, so it never arrives empty
  function introProgress() {
    const r = introEl.getBoundingClientRect(), lead = innerHeight * .6;
    return clamp((lead - r.top) / (r.height - innerHeight + lead), 0, 1);
  }
  if (!reduced) $('#down').addEventListener('click', (e) => {
    e.preventDefault();
    scrollTo({ top: introEl.offsetTop + innerHeight * .65, behavior: 'smooth' });
  });

  const renders = { say: renderSay, keys: renderKeys, fb: renderFb, sh: renderSh };

  /* ---- setup track ---- */
  const track = $('#track'), trk = $('#trk'), sli = $$('.slist li');
  function renderTrack() {
    const r = track.getBoundingClientRect();
    const p = clamp((innerHeight * .75 - r.top) / (r.height + innerHeight * .2), 0, 1);
    trk.style.strokeDashoffset = 1000 - p * 1000;
    sli.forEach((li, i) => li.classList.toggle('on', p >= i * .4 + .02));
  }

  /* ---- provider marquee: drifts, speeds up and leans with scroll velocity ---- */
  const mqRows = $$('[data-mq]').map((el) => ({ el, dir: +el.dataset.mq, x: 0 }));
  let lastY = scrollY, vel = 0;
  function renderMarquee(dt) {
    const dy = scrollY - lastY; lastY = scrollY;
    vel += (dy - vel) * .1;
    mqRows.forEach((r) => {
      const half = r.el.scrollWidth / 2;
      r.x -= r.dir * (40 + Math.abs(vel) * 18) * dt;
      if (r.x < -half) r.x += half; if (r.x > 0) r.x -= half;
      r.el.style.transform = `translate3d(${r.x}px,0,0) skewX(${clamp(-vel * .4, -12, 12)}deg)`;
    });
  }

  /* ---- odometer numbers ---- */
  function odometers() {
    $$('[data-odo]').forEach((el) => {
      const txt = el.dataset.odo; el.setAttribute('aria-label', txt); el.textContent = '';
      const cols = [];
      for (const ch of txt) {
        const col = document.createElement('span'); col.className = 'col'; col.setAttribute('aria-hidden', 'true');
        if (/\d/.test(ch)) {
          for (let k = 0; k < 30; k++) { const s = document.createElement('span'); s.textContent = k % 10; col.appendChild(s); }
          col.dataset.to = 20 + +ch; cols.push(col);
        } else { const s = document.createElement('span'); s.textContent = ch; col.appendChild(s); }
        el.appendChild(col);
      }
      new IntersectionObserver((es, o) => {
        if (!es[0].isIntersecting) return; o.disconnect();
        cols.forEach((c, i) => A.animate(c, { y: ['0em', `-${c.dataset.to}em`], duration: 2200 + i * 250, ease: 'outExpo', delay: i * 90 }));
      }, { threshold: .6 }).observe(el);
    });
  }

  /* ---- headings rise in, char by char ---- */
  function headingReveals() {
    $$('main h2').forEach((h) => {
      h.setAttribute('aria-label', h.textContent.replace(/\s+/g, ' ').trim());
      const sp = A.splitText(h, { chars: { wrap: 'clip' } });
      A.utils.set(sp.chars, { y: '110%' });
      new IntersectionObserver((es, o) => {
        if (!es[0].isIntersecting) return; o.disconnect();
        A.animate(sp.chars, { y: ['110%', '0%'], duration: 1100, delay: A.stagger(14), ease: 'outExpo' });
      }, { threshold: .4 }).observe(h);
    });
  }

  /* ---- magnetic buttons ---- */
  function magnets() {
    if (!matchMedia('(hover: hover) and (pointer: fine)').matches) return;
    $$('.mag').forEach((b) => {
      b.addEventListener('pointermove', (e) => {
        const r = b.getBoundingClientRect();
        b.style.transform = `translate(${(e.clientX - r.left - r.width / 2) * .25}px,${(e.clientY - r.top - r.height / 2) * .35}px)`;
      });
      b.addEventListener('pointerleave', () => { b.style.transform = ''; });
    });
  }

  /* ---- small looping vignettes, played only while visible ---- */
  function whenVisible(el, anim) {
    anim.pause();
    new IntersectionObserver((es) => { es[0].isIntersecting ? anim.play() : anim.pause(); }, { threshold: .3 }).observe(el);
  }
  const BAR_WIDTHS = [.98, .95, .91, .87];
  const LIMIT_REACHED = 'limit reached, requests stop';
  function vignettes() {
    const fc = { n: 0 };
    const free = A.createTimeline({ loop: true, loopDelay: 900 });
    free.add(fc, { n: [0, 48], duration: 3600, ease: 'inOutSine', modifier: Math.round, onUpdate: () => { $('#f-req').textContent = fc.n; } }, 0)
      .add('#viz-free .frow:not(.paid)', { backgroundColor: [`rgba(${T.goldRgb},0)`, `rgba(${T.goldRgb},.12)`, `rgba(${T.goldRgb},0)`], duration: 700, delay: A.stagger(380, { start: 200 }) }, 0)
      .add('#viz-free .frow.paid', { opacity: [1, .35, 1], duration: 1200 }, 1600);
    whenVisible($('#viz-free'), free);

    const bars = $$('#viz-learn .bar');
    bars.forEach((b, i) => { b.querySelector('i').style.transform = `scaleX(${BAR_WIDTHS[i]})`; if (i === 0) b.classList.add('top'); });
    const orders = [[0, 1, 2, 3], [1, 0, 3, 2], [1, 3, 0, 2], [0, 1, 2, 3]];
    const learn = A.createTimeline({ loop: true, defaults: { ease: 'inOutQuart', duration: 900 } });
    orders.forEach((ord, step) => {
      ord.forEach((barIdx, row) => {
        learn.add(bars[barIdx], { top: 22 + row * 40 }, step * 1800);
        learn.add(bars[barIdx].querySelector('i'), { scaleX: [.2, BAR_WIDTHS[row]], duration: 1100, ease: 'outExpo' }, step * 1800 + 200);
      });
      learn.call(() => bars.forEach((b, bi) => b.classList.toggle('top', bi === ord[0])), step * 1800 + 300);
    });
    whenVisible($('#viz-learn'), learn);

    const arc = A.svg.createDrawable('#g-arc');
    const g = { v: 0 };
    const lbl = $('#g-lbl');
    const budget = A.createTimeline({ loop: true, loopDelay: 400 });
    budget.add(arc, { draw: ['0 0', '0 1'], duration: 3000, ease: 'inOutCubic' }, 0)
      .add(g, { v: [0, 5], duration: 3000, ease: 'inOutCubic', onUpdate: () => { $('#g-num').textContent = '$' + g.v.toFixed(2); } }, 0)
      .call(() => { lbl.textContent = LIMIT_REACHED; lbl.classList.add('hit'); }, 3000)
      .add('#g-num', { scale: [1, 1.08, 1], duration: 500, ease: 'outBack(3)' }, 3000)
      .add({}, { duration: 1600 }, 3500)
      .call(() => { lbl.textContent = 'of $5.00 this month'; lbl.classList.remove('hit'); }, 5100);
    whenVisible($('#viz-budget'), budget);

    const modes = $$('#modes span'), pill = $('#modes .pill');
    const mt = A.createTimeline({ loop: true });
    [0, 1, 2, 3, 4, 2].forEach((i, step) => {
      mt.call(() => {
        const m = modes[i];
        A.animate(pill, { x: m.offsetLeft - 4, width: m.offsetWidth, duration: 700, ease: 'outElastic(1, .7)' });
        modes.forEach((el, mi) => el.classList.toggle('on', mi === i));
      }, step * 1400);
    });
    mt.add({}, { duration: 1 }, 6 * 1400);
    whenVisible($('#modes'), mt);

    const cta = A.createTimeline({ autoplay: false, defaults: { ease: 'outExpo' } });
    cta.add('#c-in', { rotate: [-300, -35], opacity: [0, 1], duration: 1600 }, 0)
      .add('#c-dial', { rotate: [-360, 0], scale: [.6, 1], opacity: [0, 1], duration: 2000 }, 100)
      .add('#c-core', { scale: [0, 1], duration: 900, ease: 'outBack(2.5)' }, 600);
    new IntersectionObserver((es, o) => { if (es[0].isIntersecting) { cta.play(); o.disconnect(); } }, { threshold: .5 }).observe($('#cta-mark'));
  }

  /* =============== MAIN LOOP =============== */
  let lastT = performance.now(), rafId = 0;
  function frame(now) {
    rafId = 0;
    if (document.hidden) return;
    const dt = Math.min(.05, (now - lastT) / 1000); lastT = now;
    if (heroEl.getBoundingClientRect().bottom > 0) { renderHero(dt); stepFlow(dt); }
    renderMarquee(dt);
    scenes.forEach((s) => {
      const tgt = s.name === 'say' ? introProgress() : progressOf(s.el);
      s.cur += (tgt - s.cur) * .14;
      if (Math.abs(tgt - s.cur) < .0005) s.cur = tgt;
      if (s.cur !== s.last) { renders[s.name](s.cur, s); s.last = s.cur; }
    });
    renderTrack();
    rafId = requestAnimationFrame(frame);
  }
  function scheduleFrame() {
    if (!reduced && !document.hidden && !rafId) {
      lastT = performance.now();
      rafId = requestAnimationFrame(frame);
    }
  }
  document.addEventListener('visibilitychange', () => {
    if (document.hidden && rafId) { cancelAnimationFrame(rafId); rafId = 0; }
    else scheduleFrame();
  });

  /* =============== BOOT =============== */
  // with reduced motion the traffic is one still frame, drawn again after each layout
  const still = () => { if (reduced) for (let i = 0; i < 40; i++) stepFlow(1 / 30); };
  layout();
  addEventListener('resize', () => { layout(); still(); });
  lightMq.addEventListener('change', () => { readTheme(); layout(); still(); });
  for (let i = 0; i < (innerWidth < 700 ? 500 : 1300); i++) parts.push(spawn({}, true));

  if (reduced) {
    // every scene in its finished state
    hero.speed = 1;
    still();
    scenes.forEach((s) => renders[s.name](s.name === 'sh' ? .6 : 1, s)); // .6: the masked message is still there
    ['#meta', '#forgot'].forEach((q) => { $(q).style.opacity = 1; $(q).style.transform = 'none'; });
    $$('#viz-learn .bar').forEach((b, i) => { b.classList.toggle('top', i === 0); $('i', b).style.transform = `scaleX(${BAR_WIDTHS[i]})`; });
    $('#g-num').textContent = '$5.00'; $('#g-lbl').textContent = LIMIT_REACHED; $('#g-lbl').classList.add('hit');
    trk.style.strokeDashoffset = 0; sli.forEach((li) => li.classList.add('on'));
    $$('[data-odo]').forEach((el) => { el.textContent = el.dataset.odo; });
    $('#modes span').classList.add('on'); $('#modes .pill').style.width = $('#modes span').offsetWidth + 'px';
    return;
  }
  intro();
  vignettes();
  odometers();
  headingReveals();
  magnets();
  scheduleFrame();
})();
