/* gitpulse drawings: the isometric code city and the plan, wiring,
   elevation and survey views. No libraries; SVG and canvas only. */
(function () {
  "use strict";

  const NS = "http://www.w3.org/2000/svg";
  const reduced = () => window.matchMedia("(prefers-reduced-motion: reduce)").matches;

  function esc(s) {
    return String(s).replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
  }

  function el(tag, attrs, parent) {
    const n = document.createElementNS(NS, tag);
    for (const k in attrs || {}) n.setAttribute(k, attrs[k]);
    if (parent) parent.appendChild(n);
    return n;
  }

  function text(parent, x, y, s, attrs) {
    const t = el("text", Object.assign({ x, y }, attrs || {}), parent);
    t.textContent = s;
    return t;
  }

  function color(name) {
    return getComputedStyle(document.documentElement).getPropertyValue(name).trim();
  }

  function fmt(n) {
    if (n >= 1e6) return (n / 1e6).toFixed(1) + "M";
    if (n >= 1e4) return Math.round(n / 1e3) + "k";
    if (n >= 1e3) return (n / 1e3).toFixed(1) + "k";
    return String(n);
  }

  function base(p) {
    const i = p.lastIndexOf("/");
    return i < 0 ? p : p.slice(i + 1);
  }

  // district groups a path by its first two directories.
  function district(p) {
    const parts = p.split("/");
    if (parts.length === 1) return "(root)";
    return parts.slice(0, Math.min(2, parts.length - 1)).join("/");
  }

  /* ---------- tooltip ---------- */
  const tipEl = () => document.getElementById("tip");
  function tip(ev, html) {
    const t = tipEl();
    if (!t) return;
    t.innerHTML = html;
    t.hidden = false;
    const pad = 16;
    let x = ev.clientX + pad;
    let y = ev.clientY + pad;
    const r = t.getBoundingClientRect();
    if (x + r.width > window.innerWidth - 8) x = ev.clientX - r.width - pad;
    if (y + r.height > window.innerHeight - 8) y = ev.clientY - r.height - pad;
    t.style.left = x + "px";
    t.style.top = y + "px";
  }
  function untip() {
    const t = tipEl();
    if (t) t.hidden = true;
  }

  function svgRoot(host, w, h, label) {
    host.textContent = "";
    const s = el("svg", { viewBox: `0 0 ${w} ${h}`, role: "img", "aria-label": label, preserveAspectRatio: "xMidYMid meet" }, host);
    return s;
  }

  // hatches defines the line patterns that stand in for colours.
  function hatches(svg) {
    const defs = el("defs", {}, svg);
    const ink = color("--ink");
    const red = color("--red");
    const pat = (id, d, stroke, size) => {
      const p = el("pattern", { id, width: size || 6, height: size || 6, patternUnits: "userSpaceOnUse" }, defs);
      el("path", { d, stroke, "stroke-width": 1, fill: "none", opacity: 0.8 }, p);
    };
    pat("h-ne", "M0 6L6 0M-1 1L1 -1M5 7L7 5", ink);
    pat("h-nw", "M0 0L6 6M-1 5L1 7M5 -1L7 1", ink);
    pat("h-h", "M0 3H6", ink, 6);
    pat("h-v", "M3 0V6", ink, 6);
    pat("h-x", "M0 6L6 0M0 0L6 6", ink);
    pat("h-red", "M0 6L6 0M-1 1L1 -1M5 7L7 5", red);
    const earth = el("pattern", { id: "h-earth", width: 10, height: 10, patternUnits: "userSpaceOnUse" }, defs);
    el("path", { d: "M0 10L10 0", stroke: ink, "stroke-width": 0.8, opacity: 0.45 }, earth);
    const arrow = el("marker", { id: "arr", viewBox: "0 0 10 10", refX: 9, refY: 5, markerWidth: 7, markerHeight: 7, orient: "auto-start-reverse" }, defs);
    el("path", { d: "M0 1L10 5L0 9", fill: "none", stroke: ink, "stroke-width": 1.4 }, arrow);
    return ["url(#h-solid)", "url(#h-ne)", "url(#h-nw)", "url(#h-h)", "url(#h-v)", "url(#h-x)"];
  }

  // dimension draws a measured line with arrows and a label.
  function dimension(svg, x1, y1, x2, y2, label, vertical) {
    const g = el("g", {}, svg);
    el("line", { x1, y1, x2, y2, class: "dim-line", "marker-start": "url(#arr)", "marker-end": "url(#arr)" }, g);
    if (vertical) {
      el("line", { x1: x1 - 5, y1, x2: x1 + 8, y2: y1, class: "dim-line" }, g);
      el("line", { x1: x1 - 5, y1: y2, x2: x1 + 8, y2, class: "dim-line" }, g);
      text(g, x1 - 6, (y1 + y2) / 2, label, { "text-anchor": "middle", transform: `rotate(-90 ${x1 - 6} ${(y1 + y2) / 2})` });
    } else {
      el("line", { x1, y1: y1 - 5, x2: x1, y2: y1 + 5, class: "dim-line" }, g);
      el("line", { x1: x2, y1: y2 - 5, x2, y2: y2 + 5, class: "dim-line" }, g);
      text(g, (x1 + x2) / 2, y1 - 5, label, { "text-anchor": "middle" });
    }
    return g;
  }

  /* ---------- S-02: the isometric code city ---------- */

  function cityLayout(buildings) {
    const groups = new Map();
    for (const b of buildings) {
      const d = district(b.path);
      if (!groups.has(d)) groups.set(d, []);
      groups.get(d).push(b);
    }
    const gap = 1.4;
    const districts = [];
    for (const [name, items] of groups) {
      for (const b of items) b.side = 2 + Math.sqrt(b.commits) * 1.15;
      items.sort((a, b) => b.side - a.side || a.path.localeCompare(b.path));
      const area = items.reduce((s, b) => s + (b.side + gap) * (b.side + gap), 0);
      const width = Math.max(items[0].side + gap, Math.sqrt(area) * 1.15);
      let x = 0, y = 0, row = 0;
      for (const b of items) {
        if (x > 0 && x + b.side > width) { x = 0; y += row + gap; row = 0; }
        b.lx = x; b.ly = y;
        x += b.side + gap;
        row = Math.max(row, b.side);
      }
      districts.push({ name, items, w: width, d: y + row, lines: items.reduce((s, b) => s + b.lines, 0) });
    }
    districts.sort((a, b) => b.w * b.d - a.w * a.d || a.name.localeCompare(b.name));
    const street = 4.5, pad = 1.6;
    const total = districts.reduce((s, d) => s + (d.w + 2 * pad + street) * (d.d + 2 * pad + street), 0);
    const width = Math.sqrt(total) * 1.1;
    let x = 0, y = 0, row = 0;
    for (const d of districts) {
      const w = d.w + 2 * pad, dd = d.d + 2 * pad;
      if (x > 0 && x + w > width) { x = 0; y += row + street; row = 0; }
      d.x = x; d.y = y; d.pw = w; d.pd = dd;
      for (const b of d.items) { b.x = x + pad + b.lx; b.y = y + pad + b.ly; }
      x += w + street;
      row = Math.max(row, dd);
    }
    return districts;
  }

  function city(canvas, data, opts) {
    opts = opts || {};
    const ctx = canvas.getContext("2d");
    const bs = data.buildings.map((b) => Object.assign({}, b, { h: 0, from: 0, to: 0 }));
    const districts = cityLayout(bs);
    const snaps = data.times.length;
    const byPath = new Map(bs.map((b) => [b.path, b]));
    const hot = new Set(bs.slice().sort((a, b) => b.hotspot - a.hotspot).slice(0, 8).filter((b) => b.hotspot > 0.25).map((b) => b.path));
    let maxLines = 1;
    for (const b of bs) for (const v of b.snap || [b.lines]) maxLines = Math.max(maxLines, v);
    let snap = snaps - 1;
    let view = { s: 1, ox: 0, oy: 0, hk: 1 };
    let hover = null;
    let polys = [];
    let anim = null;
    let pulses = [];
    let raf = 0;
    let palette = {};

    const sizeAt = (b, i) => (b.snap && b.snap.length ? b.snap[Math.max(0, Math.min(i, b.snap.length - 1))] : b.lines);
    const heightOf = (lines) => (lines > 0 ? Math.sqrt(lines) : 0);
    const C30 = Math.cos(Math.PI / 6), S30 = 0.5;

    function fit() {
      const dpr = window.devicePixelRatio || 1;
      const w = canvas.clientWidth, h = canvas.clientHeight;
      canvas.width = Math.round(w * dpr);
      canvas.height = Math.round(h * dpr);
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      let minX = Infinity, maxX = -Infinity, minY = Infinity, maxY = -Infinity;
      for (const d of districts) {
        for (const [gx, gy] of [[d.x, d.y], [d.x + d.pw, d.y], [d.x, d.y + d.pd], [d.x + d.pw, d.y + d.pd]]) {
          const px = (gx - gy) * C30, py = (gx + gy) * S30;
          minX = Math.min(minX, px); maxX = Math.max(maxX, px);
          minY = Math.min(minY, py); maxY = Math.max(maxY, py);
        }
      }
      const tallest = heightOf(maxLines);
      const s = Math.min((w - 60) / (maxX - minX || 1), (h - 70) / (maxY - minY + tallest * 0.0001 + 1));
      // Height gets whatever vertical room the plan leaves, capped.
      const hk = Math.min(((h - 50) - (maxY - minY) * s * 0.92) / (tallest || 1), s * 1.6);
      const usedH = (maxY - minY) * s + tallest * Math.max(hk, s * 0.25);
      const s2 = usedH > h - 40 ? s * (h - 40) / usedH : s;
      view = { s: s2, hk: Math.max(hk, s * 0.25) * (s2 / s), ox: w / 2 - ((minX + maxX) / 2) * s2, oy: h - 24 - maxY * s2 };
      palette = { ink: color("--ink"), ink3: color("--ink-3"), line: color("--line"), faint: color("--faint"), red: color("--red"), wash: color("--red-wash"), paper: color("--paper-deep"), lift: color("--paper-lift") };
    }

    const P = (x, y, z) => [view.ox + (x - y) * C30 * view.s, view.oy + (x + y) * S30 * view.s - z * view.hk];

    function face(pts) {
      ctx.beginPath();
      ctx.moveTo(pts[0][0], pts[0][1]);
      for (let i = 1; i < pts.length; i++) ctx.lineTo(pts[i][0], pts[i][1]);
      ctx.closePath();
    }

    function hatchFace(pts, col) {
      ctx.save();
      face(pts);
      ctx.clip();
      ctx.strokeStyle = col;
      ctx.lineWidth = 0.7;
      let minX = Infinity, maxX = -Infinity, minY = Infinity, maxY = -Infinity;
      for (const [x, y] of pts) { minX = Math.min(minX, x); maxX = Math.max(maxX, x); minY = Math.min(minY, y); maxY = Math.max(maxY, y); }
      ctx.beginPath();
      for (let x = minX - (maxY - minY); x < maxX; x += 4) { ctx.moveTo(x, maxY); ctx.lineTo(x + (maxY - minY), minY); }
      ctx.stroke();
      ctx.restore();
    }

    function draw(now) {
      const w = canvas.clientWidth, h = canvas.clientHeight;
      ctx.clearRect(0, 0, w, h);
      // District plates with dashed outlines and lettering.
      ctx.lineWidth = 1;
      for (const d of districts) {
        const pts = [P(d.x, d.y, 0), P(d.x + d.pw, d.y, 0), P(d.x + d.pw, d.y + d.pd, 0), P(d.x, d.y + d.pd, 0)];
        face(pts);
        ctx.fillStyle = palette.faint;
        ctx.globalAlpha = 0.35;
        ctx.fill();
        ctx.globalAlpha = 1;
        ctx.setLineDash([5, 4]);
        ctx.strokeStyle = palette.line;
        ctx.stroke();
        ctx.setLineDash([]);
        ctx.fillStyle = palette.ink3;
        ctx.font = "10px " + getComputedStyle(document.body).getPropertyValue("--mono");
        const [tx, ty] = P(d.x + d.pw * 0.02, d.y + d.pd, 0);
        ctx.save();
        ctx.translate(tx, ty + 12);
        ctx.rotate(Math.atan2(-S30, C30) * -1);
        ctx.fillText(d.name.toUpperCase(), 0, 0);
        ctx.restore();
      }
      polys = [];
      const order = bs.slice().sort((a, b) => (a.x + a.side / 2 + a.y + a.side / 2) - (b.x + b.side / 2 + b.y + b.side / 2));
      for (const b of order) {
        const s = b.side;
        if (b.h <= 0.01) {
          // An empty lot: the footprint is planned but nothing stands yet.
          const pts = [P(b.x, b.y, 0), P(b.x + s, b.y, 0), P(b.x + s, b.y + s, 0), P(b.x, b.y + s, 0)];
          face(pts);
          ctx.setLineDash([2, 3]);
          ctx.strokeStyle = palette.faint;
          ctx.stroke();
          ctx.setLineDash([]);
          continue;
        }
        const z = b.h;
        const top = [P(b.x, b.y, z), P(b.x + s, b.y, z), P(b.x + s, b.y + s, z), P(b.x, b.y + s, z)];
        const left = [P(b.x, b.y + s, 0), P(b.x + s, b.y + s, 0), P(b.x + s, b.y + s, z), P(b.x, b.y + s, z)];
        const right = [P(b.x + s, b.y, 0), P(b.x + s, b.y + s, 0), P(b.x + s, b.y + s, z), P(b.x + s, b.y, z)];
        const isHot = hot.has(b.path);
        const isHover = hover === b;
        const stroke = isHot ? palette.red : palette.ink;
        ctx.lineWidth = isHover ? 2.2 : 1;
        if (b.orphaned) ctx.setLineDash([3, 2]);
        for (const [pts, alpha] of [[left, 0.92], [right, 0.75], [top, 1]]) {
          face(pts);
          ctx.fillStyle = palette.paper;
          ctx.fill();
          if (isHot) {
            ctx.fillStyle = palette.wash;
            ctx.fill();
          } else {
            ctx.globalAlpha = alpha * 0.55;
            ctx.fillStyle = palette.lift;
            ctx.fill();
            ctx.globalAlpha = 1;
          }
        }
        if (isHot) hatchFace(right, palette.red);
        else if (b.hotspot > 0.12) hatchFace(right, palette.line);
        for (const pts of [left, right, top]) {
          face(pts);
          ctx.strokeStyle = stroke;
          ctx.stroke();
        }
        ctx.setLineDash([]);
        // Floor lines on tall buildings, one per ~25% of height.
        if (z * view.hk > 40) {
          ctx.strokeStyle = isHot ? palette.red : palette.line;
          ctx.lineWidth = 0.6;
          ctx.beginPath();
          for (let f = 0.25; f < 1; f += 0.25) {
            const a = P(b.x, b.y + s, z * f), c = P(b.x + s, b.y + s, z * f), e = P(b.x + s, b.y, z * f);
            ctx.moveTo(a[0], a[1]); ctx.lineTo(c[0], c[1]); ctx.lineTo(e[0], e[1]);
          }
          ctx.stroke();
        }
        polys.push({ b, pts: [P(b.x, b.y, z), P(b.x + s, b.y, z), P(b.x + s, b.y, 0), P(b.x + s, b.y + s, 0), P(b.x, b.y + s, 0), P(b.x, b.y + s, z)] });
      }
      // Redline call-outs on the worst hotspots.
      ctx.font = "10px " + getComputedStyle(document.body).getPropertyValue("--mono");
      let n = 0;
      for (const b of bs.filter((x) => hot.has(x.path) && x.h > 0.01).sort((a, c) => c.hotspot - a.hotspot).slice(0, 5)) {
        n++;
        const [tx, ty] = P(b.x + b.side / 2, b.y + b.side / 2, b.h);
        const lx = tx + 26 + (n % 2) * 18, ly = ty - 28 - (n % 3) * 10;
        ctx.strokeStyle = palette.red;
        ctx.fillStyle = palette.red;
        ctx.lineWidth = 1;
        ctx.beginPath();
        ctx.moveTo(tx, ty); ctx.lineTo(lx, ly); ctx.lineTo(lx + 8, ly);
        ctx.stroke();
        ctx.beginPath(); ctx.arc(tx, ty, 2.2, 0, Math.PI * 2); ctx.fill();
        // Delta revision marker.
        ctx.beginPath();
        ctx.moveTo(lx + 10, ly + 6); ctx.lineTo(lx + 17, ly - 7); ctx.lineTo(lx + 24, ly + 6); ctx.closePath();
        ctx.stroke();
        ctx.fillText(String(n), lx + 14.5, ly + 4);
        ctx.fillText(base(b.path), lx + 28, ly + 4);
      }
      // Change pulses: a ring spreading on the ground around a touched building.
      const t = now || performance.now();
      pulses = pulses.filter((p) => t - p.t0 < 1800);
      for (const p of pulses) {
        const b = byPath.get(p.path);
        if (!b) continue;
        const k = (t - p.t0) / 1800;
        const cx = b.x + b.side / 2, cy = b.y + b.side / 2, r = b.side / 2 + k * 9;
        ctx.beginPath();
        for (let a = 0; a <= Math.PI * 2 + 0.01; a += Math.PI / 24) {
          const [px, py] = P(cx + Math.cos(a) * r, cy + Math.sin(a) * r, 0);
          if (a === 0) ctx.moveTo(px, py); else ctx.lineTo(px, py);
        }
        ctx.strokeStyle = palette.red;
        ctx.globalAlpha = 1 - k;
        ctx.lineWidth = 1.5;
        ctx.stroke();
        ctx.globalAlpha = 1;
      }
    }

    function targets(i, initial) {
      for (const b of bs) {
        b.from = initial ? 0 : b.h;
        b.to = heightOf(sizeAt(b, i));
      }
    }

    function animate(duration, stagger) {
      cancelAnimationFrame(raf);
      if (reduced() || duration === 0) {
        for (const b of bs) b.h = b.to;
        anim = null;
        draw();
        return;
      }
      const t0 = performance.now();
      const maxD = Math.max(...bs.map((b) => b.x + b.y), 1);
      anim = { t0, duration, stagger, maxD };
      loop();
    }

    function loop() {
      raf = requestAnimationFrame((now) => {
        let busy = pulses.length > 0;
        if (anim) {
          let done = true;
          for (const b of bs) {
            const delay = anim.stagger ? ((b.x + b.y) / anim.maxD) * anim.stagger : 0;
            let k = (now - anim.t0 - delay) / anim.duration;
            k = Math.max(0, Math.min(1, k));
            if (k < 1) done = false;
            const e = 1 - Math.pow(1 - k, 3);
            b.h = b.from + (b.to - b.from) * e;
          }
          if (done) anim = null;
          busy = busy || !done;
        }
        draw(now);
        if (busy) loop();
      });
    }

    function hit(mx, my) {
      for (let i = polys.length - 1; i >= 0; i--) {
        const pts = polys[i].pts;
        let inside = false;
        for (let a = 0, b = pts.length - 1; a < pts.length; b = a++) {
          const [xi, yi] = pts[a], [xj, yj] = pts[b];
          if (yi > my !== yj > my && mx < ((xj - xi) * (my - yi)) / (yj - yi) + xi) inside = !inside;
        }
        if (inside) return polys[i].b;
      }
      return null;
    }

    function onMove(ev) {
      const r = canvas.getBoundingClientRect();
      const b = hit(ev.clientX - r.left, ev.clientY - r.top);
      if (b !== hover) {
        hover = b;
        if (!anim) draw();
      }
      if (b) {
        const size = sizeAt(b, snap);
        tip(ev, `<b>${esc(b.path)}</b>${fmt(size)} lines at this point<br>${b.commits} commits in total, owner ${esc(b.owner)}` +
          (hot.has(b.path) ? `<br><span class="red">hotspot ${b.hotspot.toFixed(2)}</span>` : "") +
          (b.orphaned ? `<br><span class="red">owner has gone quiet</span>` : ""));
      } else {
        untip();
      }
    }
    function onLeave() { hover = null; untip(); if (!anim) draw(); }
    function onClick(ev) {
      const r = canvas.getBoundingClientRect();
      const b = hit(ev.clientX - r.left, ev.clientY - r.top);
      if (b && opts.onPick) opts.onPick(b.path);
    }

    canvas.addEventListener("mousemove", onMove);
    canvas.addEventListener("mouseleave", onLeave);
    canvas.addEventListener("click", onClick);
    const ro = new ResizeObserver(() => { fit(); draw(); });
    ro.observe(canvas);

    fit();
    targets(snap, true);
    animate(900, 900);

    return {
      districts: districts.length,
      setSnap(i) {
        snap = Math.max(0, Math.min(snaps - 1, i));
        targets(snap, false);
        animate(380, 0);
      },
      play(onStep) {
        let i = 0;
        const step = () => {
          this.setSnap(i);
          if (onStep) onStep(i);
          if (++i < snaps) this._timer = setTimeout(step, reduced() ? 120 : 420);
        };
        clearTimeout(this._timer);
        step();
      },
      stop() { clearTimeout(this._timer); },
      pulse(paths) {
        const t0 = performance.now();
        for (const p of paths) if (byPath.has(p)) pulses.push({ path: p, t0 });
        if (!reduced() && !anim) loop();
      },
      repaint() { fit(); draw(); },
      destroy() { ro.disconnect(); cancelAnimationFrame(raf); clearTimeout(this._timer); untip(); },
    };
  }

  /* ---------- S-01: floor plan of the directories ---------- */

  function squarify(items, x, y, w, h) {
    const out = [];
    const total = items.reduce((s, i) => s + i.value, 0) || 1;
    const scale = (w * h) / total;
    let rest = items.map((i) => Object.assign({}, i, { area: i.value * scale }));
    while (rest.length) {
      const short = Math.min(w, h);
      let row = [rest[0]];
      let worst = ratio(row, short);
      let i = 1;
      while (i < rest.length) {
        const next = row.concat(rest[i]);
        const r = ratio(next, short);
        if (r > worst) break;
        row = next; worst = r; i++;
      }
      const sum = row.reduce((s, r) => s + r.area, 0);
      if (w >= h) {
        const cw = sum / h;
        let cy = y;
        for (const r of row) { const ch = r.area / cw; out.push(Object.assign(r, { x, y: cy, w: cw, h: ch })); cy += ch; }
        x += cw; w -= cw;
      } else {
        const ch = sum / w;
        let cx = x;
        for (const r of row) { const cw = r.area / ch; out.push(Object.assign(r, { x: cx, y, w: cw, h: ch })); cx += cw; }
        y += ch; h -= ch;
      }
      rest = rest.slice(row.length);
    }
    return out;
  }
  function ratio(row, short) {
    const sum = row.reduce((s, r) => s + r.area, 0);
    const mx = Math.max(...row.map((r) => r.area)), mn = Math.min(...row.map((r) => r.area));
    return Math.max((short * short * mx) / (sum * sum), (sum * sum) / (short * short * mn));
  }

  function floorplan(host, files, opts) {
    opts = opts || {};
    const W = 900, H = 600, M = 34;
    const svg = svgRoot(host, W, H, "Floor plan of the repository by directory");
    hatches(svg);
    const rooms = new Map();
    for (const f of files) {
      const d = district(f.path);
      const r = rooms.get(d) || { name: d, value: 0, files: 0, hot: 0, commits: 0 };
      r.value += f.lines; r.files++; r.commits += f.commits; r.hot = Math.max(r.hot, f.hotspot);
      rooms.set(d, r);
    }
    const list = [...rooms.values()].filter((r) => r.value > 0).sort((a, b) => b.value - a.value);
    const laid = squarify(list, M, M, W - 2 * M, H - 2 * M);
    // Outer wall, drawn double.
    el("rect", { x: M - 6, y: M - 6, width: W - 2 * M + 12, height: H - 2 * M + 12, class: "ink", "stroke-width": 2 }, svg);
    el("rect", { x: M - 2, y: M - 2, width: W - 2 * M + 4, height: H - 2 * M + 4, class: "ink", "stroke-width": 1 }, svg);
    const total = list.reduce((s, r) => s + r.value, 0);
    laid.forEach((r, i) => {
      const g = el("g", { class: "hit", tabindex: 0, role: "link", "aria-label": `${r.name}: ${r.value} lines` }, svg);
      const hotRoom = r.hot >= 0.5;
      el("rect", { x: r.x, y: r.y, width: r.w, height: r.h, fill: hotRoom ? "url(#h-red)" : "transparent", opacity: hotRoom ? 0.55 : 1 }, g);
      el("rect", { x: r.x + 1.5, y: r.y + 1.5, width: Math.max(0, r.w - 3), height: Math.max(0, r.h - 3), class: hotRoom ? "redline" : "ink", "stroke-width": 2.2 }, g);
      // A door: a gap in the wall with its swing arc.
      const dw = Math.min(22, r.w / 3, r.h / 3);
      if (dw > 8) {
        const dx = r.x + r.w - dw - 6, dy = r.y + r.h - 1.5;
        el("line", { x1: dx, y1: dy, x2: dx + dw, y2: dy, stroke: color("--paper"), "stroke-width": 4 }, g);
        el("path", { d: `M${dx} ${dy} L${dx} ${dy - dw} A${dw} ${dw} 0 0 1 ${dx + dw} ${dy}`, class: "ink", "stroke-width": 0.8 }, g);
      }
      if (r.w > 60 && r.h > 34) {
        const fit = Math.floor((r.w - 16) / 8.6);
        const label = r.name.length > fit ? "\u2026" + r.name.slice(r.name.length - fit + 1) : r.name;
        text(g, r.x + 9, r.y + 19, label.toUpperCase(), { class: hotRoom ? "lbl red-text" : "lbl" });
        text(g, r.x + 9, r.y + 33, r.w > 100 ? `${fmt(r.value)} LN  ${r.files} F` : fmt(r.value), {});
        if (r.h > 60 && r.w > 110) text(g, r.x + 9, r.y + 47, `${Math.round((r.value / total) * 100)}% OF FLOOR`, {});
      } else if (r.w > 26 && r.h > 16) {
        text(g, r.x + 4, r.y + 13, String(i + 1), {});
      }
      g.addEventListener("mousemove", (ev) => tip(ev, `<b>${esc(r.name)}</b>${fmt(r.value)} lines in ${r.files} files<br>${r.commits} file changes` + (hotRoom ? `<br><span class="red">contains a hotspot (${r.hot.toFixed(2)})</span>` : "")));
      g.addEventListener("mouseleave", untip);
      const go = () => opts.onPick && opts.onPick(r.name);
      g.addEventListener("click", go);
      g.addEventListener("keydown", (e) => { if (e.key === "Enter") go(); });
    });
    dimension(svg, M, H - 12, W - M, H - 12, `${fmt(total)} LINES`, false);
    text(svg, W - M, 22, "PLAN  NTS", { "text-anchor": "end", class: "lbl" });
    // North arrow.
    const na = el("g", { transform: `translate(${M + 10} 16)` }, svg);
    el("path", { d: "M0 10 L5 -6 L10 10 L5 5 Z", class: "ink" }, na);
    text(na, 14, 6, "N", { class: "lbl" });
    return svg;
  }

  /* ---------- S-04: coupling as a wiring diagram ---------- */

  function wiring(host, pairs, opts) {
    opts = opts || {};
    const top = pairs.slice(0, opts.limit || 36);
    const W = 1000;
    if (!top.length) { host.innerHTML = '<div class="empty">No files change together often enough yet</div>'; return null; }
    const nodes = [...new Set(top.flatMap((p) => [p.a, p.b]))].sort();
    const gapX = (W - 80) / Math.max(1, nodes.length - 1);
    const xOf = new Map(nodes.map((n, i) => [n, 40 + i * gapX]));
    const maxSpan = Math.max(...top.map((p) => Math.abs(xOf.get(p.a) - xOf.get(p.b))));
    const k = Math.min(1, 300 / (maxSpan / 2 || 1));
    const baseY = Math.max(140, (maxSpan / 2) * k + 30);
    const H = baseY + 170;
    const svg = svgRoot(host, W, H, "Wiring diagram of files that change together");
    hatches(svg);
    const maxShared = Math.max(...top.map((p) => p.shared));
    el("line", { x1: 20, y1: baseY, x2: W - 20, y2: baseY, class: "ink", "stroke-width": 1.4 }, svg);
    el("line", { x1: 20, y1: baseY + 4, x2: W - 20, y2: baseY + 4, class: "faint" }, svg);
    const arcs = [];
    for (const p of top.slice().reverse()) {
      const x1 = Math.min(xOf.get(p.a), xOf.get(p.b)), x2 = Math.max(xOf.get(p.a), xOf.get(p.b));
      const rx = (x2 - x1) / 2, ry = rx * k;
      const strong = p.degree >= 0.7;
      const path = el("path", {
        d: `M${x1} ${baseY} A${rx} ${ry} 0 0 1 ${x2} ${baseY}`,
        class: strong ? "redline hit" : "ink hit",
        "stroke-width": 0.8 + (p.shared / maxShared) * 4,
        opacity: 0.85,
      }, svg);
      path.addEventListener("mousemove", (ev) => tip(ev, `<b>${esc(p.a)}</b><b>${esc(p.b)}</b>changed together in ${p.shared} commits<br>coupling ${(p.degree * 100).toFixed(0)}%` + (strong ? '<br><span class="red">strong: a change to one usually needs the other</span>' : "")));
      path.addEventListener("mouseleave", untip);
      arcs.push({ path, p });
    }
    for (const n of nodes) {
      const x = xOf.get(n);
      const g = el("g", { class: "hit", tabindex: 0, role: "link", "aria-label": n }, svg);
      el("rect", { x: x - 4, y: baseY - 4, width: 8, height: 8, fill: color("--paper"), class: "ink", "stroke-width": 1.2 }, g);
      el("line", { x1: x, y1: baseY + 4, x2: x, y2: baseY + 14, class: "ink" }, g);
      const t = text(g, x + 3, baseY + 20, base(n), { transform: `rotate(55 ${x + 3} ${baseY + 20})` });
      t.setAttribute("class", "");
      g.addEventListener("mouseenter", (ev) => {
        for (const a of arcs) a.path.setAttribute("opacity", a.p.a === n || a.p.b === n ? 1 : 0.12);
        tip(ev, `<b>${esc(n)}</b>${arcs.filter((a) => a.p.a === n || a.p.b === n).length} coupled partners shown`);
      });
      g.addEventListener("mouseleave", () => { for (const a of arcs) a.path.setAttribute("opacity", 0.85); untip(); });
      const go = () => opts.onPick && opts.onPick(n);
      g.addEventListener("click", go);
      g.addEventListener("keydown", (e) => { if (e.key === "Enter") go(); });
    }
    text(svg, 20, 18, "WIRING DIAGRAM  /  TERMINALS SORTED BY PATH", { class: "lbl" });
    return svg;
  }

  /* ---------- S-06: weekly activity as an elevation ---------- */

  function elevation(host, weeks, people) {
    const W = 1000, H = 360, L = 50, R = 20, T = 30, B = 70;
    const svg = svgRoot(host, W, H, "Elevation of weekly commits");
    const fills = hatches(svg);
    if (!weeks.length) return svg;
    const names = people.slice(0, 5).map((p) => p.name);
    const maxC = Math.max(1, ...weeks.map((w) => w.commits));
    const bw = (W - L - R) / weeks.length;
    const y = (v) => H - B - (v / maxC) * (H - T - B);
    const ground = H - B;
    weeks.forEach((w, i) => {
      let acc = 0;
      const x = L + i * bw;
      const segs = names.map((n) => w.by_author[n] || 0);
      const other = w.commits - segs.reduce((a, b) => a + b, 0);
      segs.push(other);
      segs.forEach((v, j) => {
        if (!v) return;
        const y0 = y(acc), y1 = y(acc + v);
        const fill = j === 0 ? color("--ink") : j < names.length ? fills[j] : "url(#h-earth)";
        el("rect", { x: x + 0.5, y: y1, width: Math.max(0.5, bw - 1), height: y0 - y1, fill, stroke: color("--ink"), "stroke-width": bw > 6 ? 0.6 : 0, opacity: j === 0 ? 0.85 : 1 }, svg);
        acc += v;
      });
      if (w.commits) {
        const r = el("rect", { x, y: T, width: bw, height: ground - T, fill: "transparent", class: "hit" }, svg);
        r.addEventListener("mousemove", (ev) => tip(ev, `<b>Week of ${esc(w.start.slice(0, 10))}</b>${w.commits} commits, +${fmt(w.added)} / -${fmt(w.deleted)} lines` +
          Object.entries(w.by_author).sort((a, b) => b[1] - a[1]).slice(0, 4).map(([n, c]) => `<br>${esc(n)}: ${c}`).join("")));
        r.addEventListener("mouseleave", untip);
      }
    });
    // Ground with earth hatch.
    el("rect", { x: L - 10, y: ground, width: W - L - R + 20, height: 14, fill: "url(#h-earth)" }, svg);
    el("line", { x1: L - 10, y1: ground, x2: W - R + 10, y2: ground, class: "ink", "stroke-width": 1.6 }, svg);
    // Datum: the average week.
    const avg = weeks.reduce((s, w) => s + w.commits, 0) / weeks.length;
    el("line", { x1: L, y1: y(avg), x2: W - R, y2: y(avg), class: "redline", "stroke-dasharray": "8 4 2 4", "stroke-width": 1 }, svg);
    text(svg, W - R, y(avg) - 4, `DATUM  AVG ${avg.toFixed(1)}/WK`, { "text-anchor": "end", class: "red-text" });
    dimension(svg, L - 22, ground, L - 22, y(maxC), `${maxC} MAX`, true);
    let lastMonth = "", lastLabel = -1e9;
    weeks.forEach((w, i) => {
      const m = w.start.slice(0, 7);
      if (m !== lastMonth && (i === 0 || Number(m.slice(5)) % 3 === 1) && L + i * bw - lastLabel > 70) {
        lastLabel = L + i * bw;
        const x = L + i * bw;
        el("line", { x1: x, y1: ground + 14, x2: x, y2: ground + 22, class: "ink" }, svg);
        text(svg, x + 2, ground + 34, m, {});
      }
      lastMonth = m;
    });
    const lg = el("g", { transform: `translate(${L} ${H - 18})` }, svg);
    let lx = 0;
    names.concat(["others"]).forEach((n, j) => {
      const fill = j === 0 ? color("--ink") : j < names.length ? fills[j] : "url(#h-earth)";
      el("rect", { x: lx, y: -9, width: 14, height: 10, fill, stroke: color("--ink"), "stroke-width": 0.7 }, lg);
      text(lg, lx + 19, 0, n, {});
      lx += 34 + Math.min(150, n.length * 6.2);
    });
    return svg;
  }

  /* ---------- S-03: survey of commits against size ---------- */

  function scatter(host, files, opts) {
    opts = opts || {};
    const W = 620, H = 420, L = 56, R = 18, T = 26, B = 46;
    const svg = svgRoot(host, W, H, "Survey of change frequency against size");
    hatches(svg);
    if (!files.length) return svg;
    const maxC = Math.max(...files.map((f) => f.commits)), maxL = Math.max(...files.map((f) => f.lines));
    const minC = Math.max(1, Math.min(...files.map((f) => f.commits)) * 0.7), minL = Math.max(1, Math.min(...files.map((f) => f.lines)) * 0.7);
    const scale = (v, lo, hi) => (Math.log10(Math.max(v, lo)) - Math.log10(lo)) / (Math.log10(hi * 1.15) - Math.log10(lo) || 1);
    const lx = (v) => L + scale(v, minC, maxC) * (W - L - R);
    const ly = (v) => H - B - scale(v, minL, maxL) * (H - T - B);
    // The zone where big files change often.
    const zx = lx(maxC * 0.25), zy = ly(maxL * 0.2);
    el("rect", { x: zx, y: T, width: W - R - zx, height: zy - T, fill: "url(#h-red)", opacity: 0.35 }, svg);
    el("rect", { x: zx, y: T, width: W - R - zx, height: zy - T, class: "redline", "stroke-dasharray": "5 3", "stroke-width": 1 }, svg);
    text(svg, W - R - 6, T + 14, "HOTSPOT ZONE", { "text-anchor": "end", class: "red-text" });
    for (const v of [1, 2, 5, 10, 20, 50, 100, 200, 500, 1000, 2000, 5000, 10000, 20000]) {
      if (v >= minC && v <= maxC * 1.15) { el("line", { x1: lx(v), y1: T, x2: lx(v), y2: H - B, class: "faint" }, svg); text(svg, lx(v), H - B + 14, fmt(v), { "text-anchor": "middle" }); }
      if (v >= minL && v <= maxL * 1.15) { el("line", { x1: L, y1: ly(v), x2: W - R, y2: ly(v), class: "faint" }, svg); text(svg, L - 6, ly(v) + 3, fmt(v), { "text-anchor": "end" }); }
    }
    el("polyline", { points: `${L},${T} ${L},${H - B} ${W - R},${H - B}`, class: "ink", "stroke-width": 1.2 }, svg);
    text(svg, (L + W - R) / 2, H - 10, "COMMITS (LOG)", { "text-anchor": "middle", class: "lbl" });
    text(svg, 14, (T + H - B) / 2, "LINES (LOG)", { "text-anchor": "middle", class: "lbl", transform: `rotate(-90 14 ${(T + H - B) / 2})` });
    const top = new Set(files.slice().sort((a, b) => b.hotspot - a.hotspot).slice(0, 6).map((f) => f.path));
    for (const f of files) {
      const x = lx(f.commits), y = ly(f.lines);
      const isTop = top.has(f.path);
      const g = el("g", { class: "hit" }, svg);
      el("path", { d: `M${x - 3} ${y}H${x + 3}M${x} ${y - 3}V${y + 3}`, class: isTop ? "redline" : "ink", "stroke-width": isTop ? 1.6 : 0.9, opacity: isTop ? 1 : 0.7 }, g);
      if (isTop) el("circle", { cx: x, cy: y, r: 6, class: "redline", "stroke-width": 1 }, g);
      el("circle", { cx: x, cy: y, r: 7, fill: "transparent" }, g);
      g.addEventListener("mousemove", (ev) => tip(ev, `<b>${esc(f.path)}</b>${f.commits} commits, ${fmt(f.lines)} lines<br>hotspot ${f.hotspot.toFixed(2)}`));
      g.addEventListener("mouseleave", untip);
      g.addEventListener("click", () => opts.onPick && opts.onPick(f.path));
    }
    return svg;
  }

  /* ---------- S-06: the last year as a survey grid ---------- */

  function survey(host, days) {
    const cell = 15, L = 34, T = 22;
    const cols = Math.ceil((days.length + 7) / 7);
    const W = L + cols * cell + 10, H = T + 7 * cell + 26;
    const svg = svgRoot(host, W, H, "Commits per day over the last year");
    if (!days.length) return svg;
    const max = Math.max(1, ...days.map((d) => d.commits));
    const first = new Date(days[0].date + "T00:00:00Z");
    const offset = (first.getUTCDay() + 6) % 7;
    ["MON", "", "WED", "", "FRI", "", "SUN"].forEach((d, i) => d && text(svg, L - 6, T + i * cell + cell / 2 + 3, d, { "text-anchor": "end" }));
    let lastMonth = -1;
    days.forEach((d, i) => {
      const k = i + offset, c = Math.floor(k / 7), r = k % 7;
      const x = L + c * cell + cell / 2, y = T + r * cell + cell / 2;
      const dt = new Date(d.date + "T00:00:00Z");
      if (dt.getUTCMonth() !== lastMonth && r === 0) {
        lastMonth = dt.getUTCMonth();
        text(svg, x - cell / 2, T - 8, dt.toLocaleString("en", { month: "short", timeZone: "UTC" }).toUpperCase(), {});
      }
      if (d.commits === 0) {
        el("circle", { cx: x, cy: y, r: 0.9, fill: color("--ink-3") }, svg);
      } else {
        const rr = 1.8 + Math.sqrt(d.commits / max) * 4.8;
        const c2 = el("circle", { cx: x, cy: y, r: rr, class: d.commits >= max * 0.75 ? "redline" : "ink", "stroke-width": 1.1 }, svg);
        el("path", { d: `M${x - 1.5} ${y}H${x + 1.5}M${x} ${y - 1.5}V${y + 1.5}`, class: "ink", "stroke-width": 0.8 }, svg);
        const hitC = el("circle", { cx: x, cy: y, r: cell / 2, fill: "transparent", class: "hit" }, svg);
        hitC.addEventListener("mousemove", (ev) => tip(ev, `<b>${esc(d.date)}</b>${d.commits} commit${d.commits === 1 ? "" : "s"}`));
        hitC.addEventListener("mouseleave", untip);
        void c2;
      }
    });
    return svg;
  }

  /* ---------- small drawings ---------- */

  // profile draws a file's size over time as a section with hatched fill.
  function profile(host, values, times) {
    const W = 620, H = 200, L = 46, R = 14, T = 20, B = 30;
    const svg = svgRoot(host, W, H, "File size over time");
    hatches(svg);
    if (!values || !values.length) return svg;
    const max = Math.max(1, ...values);
    const x = (i) => L + (i / Math.max(1, values.length - 1)) * (W - L - R);
    const y = (v) => H - B - (v / max) * (H - T - B);
    const pts = values.map((v, i) => `${x(i)},${y(v)}`);
    el("path", { d: `M${x(0)},${H - B} L${pts.join(" L")} L${x(values.length - 1)},${H - B} Z`, fill: "url(#h-ne)", opacity: 0.6 }, svg);
    el("polyline", { points: pts.join(" "), class: "ink", "stroke-width": 1.8 }, svg);
    el("line", { x1: L, y1: H - B, x2: W - R, y2: H - B, class: "ink", "stroke-width": 1.4 }, svg);
    dimension(svg, L - 16, H - B, L - 16, y(max), fmt(max), true);
    if (times && times.length) {
      text(svg, L, H - 10, times[0].slice(0, 10), {});
      text(svg, W - R, H - 10, times[times.length - 1].slice(0, 10), { "text-anchor": "end" });
    }
    return svg;
  }

  // ruler draws 24 hourly ticks like the edge of a scale rule.
  function ruler(host, hours) {
    const W = 480, H = 86, L = 12, R = 12;
    const svg = svgRoot(host, W, H, "Commits by hour of day");
    const max = Math.max(1, ...hours);
    const step = (W - L - R) / 24;
    el("line", { x1: L, y1: 60, x2: W - R, y2: 60, class: "ink", "stroke-width": 1.2 }, svg);
    hours.forEach((v, i) => {
      const x = L + i * step + step / 2;
      const h = 4 + (v / max) * 44;
      el("line", { x1: x, y1: 60, x2: x, y2: 60 - h, class: v >= max * 0.8 ? "redline" : "ink", "stroke-width": Math.max(2, step * 0.45) }, svg);
      if (i % 3 === 0) text(svg, x, 76, String(i).padStart(2, "0"), { "text-anchor": "middle" });
      const r = el("rect", { x: x - step / 2, y: 8, width: step, height: 56, fill: "transparent", class: "hit" }, svg);
      r.addEventListener("mousemove", (ev) => tip(ev, `<b>${String(i).padStart(2, "0")}:00 to ${String(i).padStart(2, "0")}:59</b>${v} commits`));
      r.addEventListener("mouseleave", untip);
    });
    return svg;
  }

  function spark(host, values, w, h) {
    w = w || 220; h = h || 34;
    const svg = svgRoot(host, w, h, "Weekly commits");
    if (!values.length) return svg;
    const max = Math.max(1, ...values);
    const pts = values.map((v, i) => `${(i / Math.max(1, values.length - 1)) * (w - 2) + 1},${h - 2 - (v / max) * (h - 6)}`);
    el("line", { x1: 0, y1: h - 1.5, x2: w, y2: h - 1.5, class: "faint" }, svg);
    el("polyline", { points: pts.join(" "), class: "ink", "stroke-width": 1.2 }, svg);
    return svg;
  }

  window.Viz = { city, floorplan, wiring, elevation, scatter, survey, profile, ruler, spark, tip, untip, esc, fmt, base, district };
})();
