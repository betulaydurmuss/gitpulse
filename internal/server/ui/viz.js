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

  window.Viz = { tip, untip, esc, fmt, base, district };
})();
