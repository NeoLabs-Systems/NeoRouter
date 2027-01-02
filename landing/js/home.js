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

  /* =============== THE ROADS: requests run from the left edge to the right edge, and where they
     meet and split again their lanes are the two shapes of the NeoRouter logo (100 x 100 grid) =============== */
  const PAINT = {
    dark: { front: '141,185,250', back: '70,119,192', both: '244,241,236', a: [1, 1, 1], onBoth: 'rgba(31,31,36,.16)', onRoad: 'rgba(255,255,255,.95)' },
    light: { front: '70,119,192', back: '70,119,192', both: '70,119,192', a: [.62, .4, 1], onBoth: 'rgba(255,255,255,.9)', onRoad: 'rgba(255,255,255,.95)' },
  };
  const FRONT = new Path2D('M18 39H44C60 39 58 20 82 20V42C70 42 66 61 44 61H18Z');
  const BACK = new Path2D('M18 61H44C60 61 58 80 82 80V58C70 58 66 39 44 39H18Z');
  const bez = (a, b, c, d, t) => { const u = 1 - t; return u * u * u * a + 3 * u * u * t * b + 3 * u * t * t * c + t * t * t * d; };
  const ENTER = 24, STRAIGHT = 4, FORK = 20, LEAVE = 24; // points per part of a lane
  const IN = ENTER, SPLIT = ENTER + STRAIGHT, OUT = SPLIT + FORK, LAST = OUT + LEAVE;

  // opt: lanes per road, pulses, place(W, H) -> [grid unit in px, x, y], from(v, H), to(road, v, H)
  function roads(cv, opt) {
    const g = cv.getContext('2d'), lanes = [], pulses = [], mouse = { x: -9999, y: -9999 };
    const R = { W: 0, H: 0, U: 1, CX: 0, CY: 0, mouse, pulses, shown: 0, rush: 1, choose: null, arrive: null, onClick: null };
    let clock = 0, leftInk, rightInk = [], fuse;
    R.layout = () => {
      const dpr = Math.min(devicePixelRatio || 1, 2), W = R.W = cv.clientWidth, H = R.H = cv.clientHeight;
      cv.width = W * dpr; cv.height = H * dpr; R.dpr = dpr;
      const [U, CX, CY] = opt.place(W, H); R.U = U; R.CX = CX; R.CY = CY;
      const X = (x) => CX + (x - 50) * U, Y = (y) => CY + (y - 50) * U;
      lanes.length = 0;
      for (let k = 0; k < opt.lanes * 2; k++) {
        const road = k % 2, n = opt.lanes, v = ((k >> 1) + .5) / n;
        const w = road ? 1 - v : v, side = (y) => (road ? 100 - y : y);
        const y0 = opt.from(v, H), y1 = opt.to(road, w, H), a = Y(39 + 22 * v);
        const x = new Float32Array(LAST + 1), y = new Float32Array(LAST + 1);
        for (let i = 0; i <= LAST; i++) {
          if (i <= IN) { const t = i / ENTER; x[i] = bez(-30, W * .14, lerp(X(18), 0, .42), X(18), t); y[i] = bez(y0, y0, a, a, t); }
          else if (i <= SPLIT) { x[i] = X(lerp(18, 44, (i - IN) / STRAIGHT)); y[i] = a; }
          else if (i <= OUT) {
            const t = (i - SPLIT) / FORK;
            x[i] = X(bez(44, lerp(60, 66, w), lerp(58, 70, w), 82, t)); y[i] = Y(side(bez(lerp(39, 61, w), lerp(39, 61, w), lerp(20, 42, w), lerp(20, 42, w), t)));
          } else {
            const t = (i - OUT) / LEAVE, b = Y(side(lerp(20, 42, w)));
            x[i] = bez(X(82), lerp(X(82), W, .42), W * .86, W + 30, t); y[i] = bez(b, b, y1, y1, t);
          }
        }
        lanes.push({ road, v, w, x, y, px: new Float32Array(LAST + 1), py: new Float32Array(LAST + 1), late: Math.random() });
      }
      const C = PAINT[T.light ? 'light' : 'dark'];
      const fade = (x0, x1, rgb, stops) => { const gr = g.createLinearGradient(x0, 0, x1, 0); stops.forEach(([o, a]) => gr.addColorStop(o, `rgba(${rgb},${a})`)); return gr; };
      leftInk = fade(0, X(18), C.both, [[0, .07], [.55, .16], [1, .62]]);
      fuse = fade(X(22), X(44), C.both, [[0, 0], [1, 1]]);
      rightInk = [C.front, C.back].map((c) => fade(X(82), W, c, [[0, .8], [.45, .3], [1, .12]]));
    };
    const spawn = (q, t) => { q.lane = Math.floor(Math.random() * lanes.length); q.t = t; q.v = .12 + Math.random() * .1; q.gold = Math.random() < .1; q.dx = q.dy = 0; q.forked = t * LAST > SPLIT; return q; };
    R.fill = (n) => { pulses.length = 0; for (let i = 0; i < n; i++) pulses.push(spawn({}, Math.random())); };
    // a burst of requests that starts at a point and finds its way into the lanes
    R.burst = (cx, cy, n) => {
      for (let i = 0; i < n; i++) {
        const q = spawn(pulses[Math.floor(Math.random() * pulses.length)], 0), l = lanes[q.lane];
        let at = 2; while (at < IN - 4 && l.x[at] < cx) at++;
        q.t = at / LAST; q.v = .2 + Math.random() * .12; q.gold = true; q.dx = cx - l.x[at] + (Math.random() - .5) * 30; q.dy = cy - l.y[at] + (Math.random() - .5) * 30;
      }
    };
    R.lanes = lanes;

    const run = (l, a, b, path) => { path.moveTo(l.px[a], l.py[a]); for (let i = a + 1; i <= b; i++) path.lineTo(l.px[i], l.py[i]); };
    R.draw = (dt, cam) => {
      clock += dt;
      const C = PAINT[T.light ? 'light' : 'dark'], { W, H, U, CX, CY } = R, z = cam ? cam.z : 1, thin = 1 / Math.sqrt(z);
      const home = () => {
        g.setTransform(R.dpr, 0, 0, R.dpr, 0, 0);
        if (cam) { g.translate(cam.sx, cam.sy); g.scale(z, z); g.translate(-cam.x, -cam.y); }
      };
      g.setTransform(R.dpr, 0, 0, R.dpr, 0, 0); g.clearRect(0, 0, W, H); home();

      // the lanes sway outside the logo and make way for the cursor
      const x18 = CX - 32 * U, x82 = CX + 32 * U;
      for (const l of lanes) {
        for (let i = 0; i <= LAST; i++) {
          let x = l.x[i], y = l.y[i];
          const off = x < x18 ? (x18 - x) / x18 : x > x82 ? (x - x82) / (W - x82) : 0;
          if (off > 0) {
            y += Math.sin(clock * .5 + l.v * 5 + x * .006) * 9 * Math.min(1, off * 2);
            const dx = x - mouse.x, dy = y - mouse.y, d = Math.hypot(dx, dy);
            if (d < 130) y += (dy < 0 ? -1 : 1) * Math.pow(1 - d / 130, 2) * 46 * Math.min(1, off * 3);
          }
          l.px[i] = x; l.py[i] = y;
        }
      }
      // how far each lane has been drawn while the page opens
      const end = (l) => Math.round(LAST * clamp(R.shown * 1.35 - l.late * .35, 0, 1));
      const outer = [new Path2D(), new Path2D(), new Path2D()], inner = [new Path2D(), new Path2D()];
      for (const l of lanes) {
        const e = end(l);
        if (e > 0) run(l, 0, Math.min(e, IN), outer[2]);
        if (e > IN) run(l, IN, Math.min(e, OUT), inner[l.road]);
        if (e > OUT) run(l, OUT, e, outer[l.road]);
      }
      g.lineCap = 'butt'; g.lineJoin = 'round';
      g.lineWidth = 1.1 * thin; g.strokeStyle = leftInk; g.stroke(outer[2]);
      [0, 1].forEach((r) => { g.strokeStyle = rightInk[r]; g.stroke(outer[r]); });

      // inside the logo the lanes are wide, and where the roads overlap they fuse into one
      const lane = 22 * U / opt.lanes * .68;
      const clip = (path) => { const m = new Path2D(); m.addPath(path, new DOMMatrix([U, 0, 0, U, CX - 50 * U, CY - 50 * U])); g.clip(m); };
      g.lineWidth = lane;
      [[1, BACK, C.back], [0, FRONT, C.front]].forEach(([r, shape, rgb]) => {
        g.save(); clip(shape); g.strokeStyle = `rgba(${rgb},${C.a[r]})`; g.stroke(inner[r]); g.restore();
      });
      g.save(); clip(FRONT); clip(BACK); g.strokeStyle = `rgb(${C.both})`; g.stroke(inner[0]);
      g.globalAlpha = seg(R.shown, .45, .8); g.fillStyle = fuse; g.fillRect(x18, CY - 50 * U, 64 * U, 100 * U); g.restore();

      // the requests
      const ink = new Path2D(), gold = new Path2D(), inInk = new Path2D(), inGold = new Path2D();
      for (const q of pulses) {
        q.t += dt * q.v * R.rush; q.dx *= 1 - Math.min(1, dt * 2.6); q.dy *= 1 - Math.min(1, dt * 2.6);
        if (q.t >= 1) { if (R.arrive) R.arrive(q, lanes[q.lane]); spawn(q, 0); continue; }
        let l = lanes[q.lane];
        if (!q.forked && q.t * LAST >= SPLIT - 2) {
          q.forked = true;
          const next = R.choose && R.choose(l); // the provider is busy: take another lane from here
          if (next !== null && next !== undefined && next !== false) { const i = Math.round(q.t * LAST), to = lanes[next]; q.dy += l.py[i] - to.py[i]; q.lane = next; q.gold = true; l = to; }
        }
        const f = q.t * LAST, a = Math.max(0, f - (f > IN && f < OUT + 2.4 ? 1.5 : 2.4)), e = end(l);
        if (f >= e && R.shown < 1) continue;
        const at = (u) => { const i = Math.min(LAST - 1, Math.floor(u)), r = u - i; return [lerp(l.px[i], l.px[i + 1], r) + q.dx, lerp(l.py[i], l.py[i + 1], r) + q.dy]; };
        const inside = f > IN && a < OUT, path = inside ? (q.gold ? inGold : inInk) : (q.gold ? gold : ink);
        path.moveTo(...at(a)); for (let i = Math.floor(a) + 1; i < f; i++) path.lineTo(...at(i)); path.lineTo(...at(f));
      }
      g.lineCap = 'round';
      const glow = `rgba(${T.goldRgb},.95)`;
      g.lineWidth = 1.5 * thin; g.strokeStyle = `rgba(${T.inkRgb},${T.light ? .5 : .75})`; g.stroke(ink); g.strokeStyle = glow; g.lineWidth = 2 * thin; g.stroke(gold);
      g.lineWidth = Math.max(1.4, lane * .5); g.strokeStyle = C.onRoad; g.stroke(inInk); g.strokeStyle = glow; g.stroke(inGold);
      g.save(); clip(FRONT); clip(BACK); g.strokeStyle = C.onBoth; g.stroke(inInk); g.restore();
    };
    return R;
  }

  /* =============== HERO =============== */
  const PROVS = ['Groq', 'Google', 'Mistral', 'OpenRouter', 'Cerebras', 'DeepSeek'];
  const APPS = ['Chat app', 'Code editor', 'Writing tool', 'Automations'];
  const APP_Y = [.18, .31, .44, .57], PROV_Y = [.155, .24, .325, .45, .535, .62];
  const hero = { cur: 0 };
  const flowCv = $('#flow');
  const within = (v, n) => { const i = Math.min(n - 1, Math.floor(v * n)); return [i, v * n - i - .5]; }; // which of n ends a lane belongs to, and where in its bundle
  const flow = roads(flowCv, {
    lanes: innerWidth < 700 ? 12 : 18,
    place: (W, H) => (W < 900 ? [Math.min(W * .0088, H * .005), W / 2, H * .3] : [Math.min(W * .0047, H * .0074), W / 2, H * .38]),
    from: (v, H) => { const [i, r] = within(v, 4); return H * APP_Y[i] + r * H * .05; },
    to: (road, w, H) => { const [i, r] = within(w, 3); return H * PROV_Y[road ? 5 - i : i] + (road ? -r : r) * H * .035; },
  });
  const provOf = (l) => { const i = within(l.w, 3)[0]; return l.road ? 5 - i : i; };
  const flash = new Array(6).fill(0), appFlash = new Array(4).fill(0);
  const busy = new Array(6).fill(0); // seconds a provider stays busy
  flow.arrive = (q, l) => { if (q.gold) flash[provOf(l)] = 1; };
  flow.choose = (l) => {
    appFlash[within(l.v, 4)[0]] = 1;
    if (busy[provOf(l)] <= 0) return null;
    const free = flow.lanes.map((m, i) => i).filter((i) => busy[provOf(flow.lanes[i])] <= 0);
    return free[Math.floor(Math.random() * free.length)];
  };
  let busyClock = 3;
  function stepFlow(dt, cam) {
    // now and then a provider is rate-limited for a moment
    busyClock -= dt;
    if (busyClock <= 0) { busy[Math.floor(Math.random() * 6)] = 2.6; busyClock = 3.5 + Math.random() * 2; }
    for (let i = 0; i < 6; i++) busy[i] = Math.max(0, busy[i] - dt);
    flow.rush = 1 + hero.cur * 3;
    flow.draw(dt, cam);

    // endpoints: apps on the left, providers on the right
    const { W, H, dpr } = flow, fx = flowCv.getContext('2d');
    const la = W < 900 ? 0 : (1 - seg(hero.cur, 0, .16)) * seg(flow.shown, .5, 1);
    if (la <= 0) return;
    fx.setTransform(dpr, 0, 0, dpr, 0, 0);
    fx.font = '500 12px "Geist Mono", ui-monospace, monospace';
    fx.textBaseline = 'middle'; fx.textAlign = 'left';
    APPS.forEach((n, i) => {
      appFlash[i] *= .94;
      fx.globalAlpha = la * (.5 + appFlash[i] * .5); fx.fillStyle = T.ink;
      fx.fillText(n, 28, H * APP_Y[i] - H * .025 - 16);
    });
    fx.textAlign = 'right';
    PROVS.forEach((n, i) => {
      flash[i] *= .95;
      const y = H * PROV_Y[i] - H * .0175 - 13;
      fx.globalAlpha = busy[i] > 0 ? la * Math.min(1, busy[i] * 2) : la * (.5 + flash[i] * .5);
      fx.fillStyle = busy[i] > 0 ? T.rust : flash[i] > .2 ? T.gold : T.ink;
      fx.fillText(busy[i] > 0 ? n + '  busy' : n, W - 28, y);
    });
    fx.globalAlpha = 1;
  }

  // click into the stream: send a burst of requests from the cursor
  flowCv.addEventListener('pointerdown', (e) => { if (hero.cur < .1) flow.burst(e.clientX, e.clientY, 14); });
  addEventListener('pointermove', (e) => { if (e.pointerType === 'mouse') { flow.mouse.x = e.clientX; flow.mouse.y = e.clientY; } }, { passive: true });
  document.addEventListener('pointerleave', () => { flow.mouse.x = flow.mouse.y = -9999; });

  function intro() {
    const split = A.splitText('#h1', { chars: { wrap: 'clip' } });
    A.createTimeline({ defaults: { ease: 'outExpo' } })
      .add(flow, { shown: [0, 1], duration: 2400, ease: 'inOutCubic' }, 0)
      .add(split.chars, { y: ['115%', '0%'], rotate: [6, 0], duration: 1200, delay: A.stagger(18) }, 450)
      .add('.intro-fade', { opacity: [0, 1], y: [18, 0], duration: 1100, delay: A.stagger(90) }, 900)
      .call(() => split.chars.forEach((c) => { c.parentElement.style.overflow = 'visible'; }), 2600); // unclip descenders without reflowing the line
  }

  const heroEl = $('#hero'), heroPin = $('.hero-pin'), heroUI = $('#hero-ui'), veil = $('#veil');
  function renderHero(dt) {
    hero.cur += (progressOf(heroEl) - hero.cur) * .12;
    const p = hero.cur;
    // scrolling drives up to the fork and through between the two roads
    const go = seg(p, .02, .95, E.inOutQuad), x = flow.CX + 30 * flow.U;
    const cam = { z: 1 + Math.pow(seg(p, .02, 1), 2.4) * 13, x, y: flow.CY, sx: lerp(x, flow.W / 2, go), sy: lerp(flow.CY, flow.H / 2, go) };
    const u = seg(p, 0, .28);
    heroUI.style.opacity = String(1 - u);
    heroUI.style.transform = `translateY(${-u * 120}px)`;
    heroUI.style.filter = u > 0 ? `blur(${u * 8}px)` : 'none';
    heroPin.style.setProperty('--shade', String(1 - u));
    veil.style.opacity = String(seg(p, .72, .98));
    stepFlow(dt, cam);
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
  function renderFb(p, s) {
    caps(s, p, [.32, .72]);
    const q = seg(p, 0, .12, E.outCubic);
    $('#fb-q').style.opacity = q; $('#fb-q').style.transform = `translateY(${lerp(14, 0, q)}px)`;
    $('#fb-qt').textContent = QUESTION.slice(0, Math.round(seg(p, .02, .14) * QUESTION.length));
    const go = seg(p, .14, .32, E.inOutCubic);
    const back = seg(p, .42, .52, E.inOutQuad);
    const go2 = seg(p, .56, .74, E.inOutCubic);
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

  }

  /* =============== CLOSING: the same roads once more, above the last call to action =============== */
  const closingCv = $('#closing');
  const closing = roads(closingCv, {
    lanes: 9,
    place: (W, H) => [H * .0125, W / 2, H / 2],
    from: (v, H) => H * (.06 + v * .88),
    to: (road, w, H) => H * (road ? .97 - w * .36 : .03 + w * .36),
  });
  closingCv.addEventListener('pointermove', (e) => { closing.mouse.x = e.offsetX; closing.mouse.y = e.offsetY; }, { passive: true });
  closingCv.addEventListener('pointerleave', () => { closing.mouse.x = closing.mouse.y = -9999; });
  function renderClosing(dt) {
    const b = closingCv.getBoundingClientRect();
    if (b.bottom < 0 || b.top > innerHeight) return;
    if (b.top < innerHeight * .85) closing.shown = Math.min(1, closing.shown + dt / 2.2);
    closing.draw(dt);
  }

  /* =============== MAIN LOOP =============== */
  let lastT = performance.now(), rafId = 0;
  function frame(now) {
    rafId = 0;
    if (document.hidden) return;
    const dt = Math.min(.05, (now - lastT) / 1000); lastT = now;
    if (heroEl.getBoundingClientRect().bottom > 0) renderHero(dt);
    renderMarquee(dt);
    renderClosing(dt);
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
  const layout = () => { flow.layout(); closing.layout(); };
  const still = () => { if (reduced) { flow.shown = closing.shown = 1; stepFlow(0); closing.draw(0); } };
  layout();
  flow.fill(innerWidth < 700 ? 60 : 130); closing.fill(innerWidth < 700 ? 30 : 60);
  addEventListener('resize', () => { layout(); still(); });
  lightMq.addEventListener('change', () => { readTheme(); layout(); still(); });

  if (reduced) {
    // every scene in its finished state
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
