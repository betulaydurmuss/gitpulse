/* gitpulse panel: routing, data loading and the sheets. */
(function () {
  "use strict";

  const V = window.Viz;
  const esc = V.esc, fmt = V.fmt;
  const $ = (s, r) => (r || document).querySelector(s);
  const sheetEl = $("#sheet");

  const SHEETS = {
    plan: { no: "S-01", title: "Site plan", scale: "NTS", render: plan },
    city: { no: "S-02", title: "Code city", scale: "ISO", render: city },
    hotspots: { no: "S-03", title: "Hotspots", scale: "LOG", render: hotspots },
    coupling: { no: "S-04", title: "Coupling", scale: "NTS", render: coupling },
    owners: { no: "S-05", title: "Knowledge", scale: "NTS", render: owners },
    timeline: { no: "S-06", title: "Elevation", scale: "1 WK", render: timeline },
    file: { no: "D-01", title: "File detail", scale: "1:1", render: fileSheet },
    author: { no: "D-02", title: "Person detail", scale: "1:1", render: authorSheet },
  };

  const state = { meta: null, head: "", cityCtl: null, sort: "hotspot", q: "", lastECN: null };

  /* ---------- token and API ---------- */
  const params = new URLSearchParams(location.search);
  let token = "";
  try {
    if (params.get("token")) sessionStorage.setItem("gitpulse-token", params.get("token"));
    token = sessionStorage.getItem("gitpulse-token") || "";
  } catch (e) {
    token = params.get("token") || "";
  }

  async function api(path) {
    const res = await fetch(path, { headers: token ? { Authorization: "Bearer " + token } : {} });
    if (!res.ok) {
      let msg = res.status + " " + res.statusText;
      try { msg = (await res.json()).error || msg; } catch (e) { /* not JSON */ }
      throw new Error(msg);
    }
    return res.json();
  }

  /* ---------- helpers ---------- */
  function day(s) { return s ? s.slice(0, 10) : "-"; }
  function ago(s) {
    const d = (Date.now() - new Date(s).getTime()) / 1000;
    if (d < 90) return "just now";
    if (d < 5400) return Math.round(d / 60) + " min ago";
    if (d < 129600) return Math.round(d / 3600) + " h ago";
    if (d < 86400 * 60) return Math.round(d / 86400) + " days ago";
    return Math.round(d / (86400 * 30)) + " months ago";
  }
  function path(p) {
    const i = p.lastIndexOf("/");
    return i < 0 ? esc(p) : `<span>${esc(p.slice(0, i + 1))}</span>${esc(p.slice(i + 1))}`;
  }
  const fileLink = (p) => "#/file/" + encodeURIComponent(p);
  const authorLink = (n) => "#/author/" + encodeURIComponent(n);

  function bubble(n, sheet) { return `<span class="bubble"><span>${n}</span><span>${sheet}</span></span>`; }
  function detailTitle(n, sheet, title, extra) {
    return `<h2 class="detail-title">${bubble(n, sheet)}${esc(title)}${extra ? `<em>${extra}</em>` : ""}</h2>`;
  }

  // hydrate applies data-w widths through the CSSOM so no inline style
  // attributes are needed under the content security policy.
  function hydrate(root) {
    root.querySelectorAll("[data-w]").forEach((n) => { n.style.width = Math.max(0, Math.min(100, Number(n.dataset.w))) + "%"; });
  }

  function rowLinks(root) {
    root.querySelectorAll("tr[data-href]").forEach((tr) => {
      tr.classList.add("row-link");
      tr.tabIndex = 0;
      tr.addEventListener("click", () => { location.hash = tr.dataset.href; });
      tr.addEventListener("keydown", (e) => { if (e.key === "Enter") location.hash = tr.dataset.href; });
    });
  }

  function dim(value, max, hot) {
    const w = max > 0 ? (value / max) * 100 : 0;
    return `<div class="dim${hot ? " hot" : ""}"><i data-w="${w.toFixed(1)}"></i></div>`;
  }

  function shareBar(authors) {
    const top = authors.slice(0, 5);
    const rest = authors.slice(5).reduce((s, a) => s + a.share, 0);
    const segs = top.map((a) => ({ name: a.name, share: a.share }));
    if (rest > 0.001) segs.push({ name: "others", share: rest });
    const bar = segs.map((s) => `<span data-w="${(s.share * 100).toFixed(1)}" title="${esc(s.name)} ${(s.share * 100).toFixed(0)}%"></span>`).join("");
    const key = segs.map((s, i) => `<span><i class="k${i}"></i>${esc(s.name)} ${(s.share * 100).toFixed(0)}%</span>`).join("");
    return `<div class="share">${bar}</div><div class="share-key">${key}</div>`;
  }

  function setTitleBlock(sheet) {
    $("#tb-title").textContent = sheet.title;
    $("#tb-sheet").textContent = sheet.no;
    $("#tb-scale").textContent = sheet.scale;
    $("#tb-rev").textContent = state.head ? state.head.slice(0, 7) : "-";
    $("#tb-date").textContent = new Date().toISOString().slice(0, 10);
  }

  function voidSheet(err) {
    const t = $("#tpl-error").content.cloneNode(true);
    t.querySelector(".void-msg").textContent = err.message || String(err);
    sheetEl.textContent = "";
    sheetEl.appendChild(t);
  }

  /* ---------- router ---------- */
  let renderSeq = 0;
  async function route(quiet) {
    const parts = location.hash.replace(/^#\/?/, "").split("/");
    const name = SHEETS[parts[0]] ? parts[0] : "plan";
    const arg = parts.slice(1).map(decodeURIComponent).join("/");
    const sheet = SHEETS[name];
    document.querySelectorAll(".sheets a").forEach((a) => {
      const on = a.dataset.sheet === name || (name === "file" && a.dataset.sheet === "hotspots") || (name === "author" && a.dataset.sheet === "owners");
      a.classList.toggle("on", on);
      if (on) a.setAttribute("aria-current", "page"); else a.removeAttribute("aria-current");
    });
    setTitleBlock(sheet);
    const seq = ++renderSeq;
    try {
      const out = await sheet.render(arg, quiet);
      if (seq !== renderSeq || out === null) return;
      if (state.cityCtl) { state.cityCtl.destroy(); state.cityCtl = null; }
      sheetEl.innerHTML = typeof out === "string" ? out : out.html;
      if (out.after) out.after(sheetEl);
      hydrate(sheetEl);
      rowLinks(sheetEl);
      if (!quiet) {
        sheetEl.classList.remove("enter");
        void sheetEl.offsetWidth;
        sheetEl.classList.add("enter");
        sheetEl.focus({ preventScroll: true });
      }
      document.title = `${sheet.title} - ${state.meta ? state.meta.name : "gitpulse"}`;
    } catch (err) {
      if (seq === renderSeq) voidSheet(err);
    }
  }

  // mount hands the router a sheet to draw if it is still the current one.
  function mount(html, after) {
    return { html, after };
  }

  /* ---------- S-01 site plan ---------- */
  async function plan() {
    const [s, files] = await Promise.all([api("/api/summary"), api("/api/files?limit=5000")]);
    state.head = s.head;
    $("#tb-rev").textContent = s.head.slice(0, 7);
    const span = Math.max(1, Math.round((new Date(s.last) - new Date(s.first)) / 86400000));
    const totalLang = s.languages.reduce((a, l) => a + l.value, 0) || 1;
    const maxHot = s.hotspots.length ? s.hotspots[0].hotspot : 1;
    const html = `
      <div class="sheet-head">
        <h1><small>${esc(state.meta.repo)}</small>Site plan</h1>
        <p>The repository as a building: rooms are directories sized by lines of code. Hatched red rooms hold a hotspot, a file that is both large and changed often.</p>
      </div>
      <div class="grid g-plan">
        <div class="grid">
          <section class="detail corner">
            ${detailTitle(1, "S-01", "General notes")}
            <ol class="notes">
              <li><span><b>${fmt(s.commits)}</b>commits over ${span} days<small>${day(s.first)} to ${day(s.last)}</small></span></li>
              <li><span><b>${s.authors}</b>authors, ${s.active_authors} active<small>active means a commit inside the stale window</small></span></li>
              <li><span><b>${fmt(s.files)}</b>files, ${fmt(s.lines)} lines<small>estimated from the history; lock files and vendored code excluded</small></span></li>
              <li class="${s.bus_factor <= 2 ? "red" : ""}"><span><b>${s.bus_factor}</b>bus factor<small>people whose departure would orphan half of the files</small></span></li>
              <li class="${s.orphaned ? "red" : ""}"><span><b>${s.orphaned}</b>orphaned files<small>owned by someone who has gone quiet</small></span></li>
              <li><span><b>${fmt(s.churn)}</b>lines of churn<small>every line ever added or removed</small></span></li>
            </ol>
          </section>
          <section class="detail">
            ${detailTitle(2, "S-01", "Material schedule")}
            <table class="schedule compact">
              <thead><tr><th>Material</th><th class="n">Lines</th><th>Share</th></tr></thead>
              <tbody>${s.languages.slice(0, 8).map((l) => `<tr><td>${esc(l.name)}</td><td class="n">${fmt(l.value)}</td><td>${dim(l.value, totalLang)}</td></tr>`).join("")}</tbody>
            </table>
          </section>
        </div>
        <section class="detail corner">
          ${detailTitle(3, "S-01", "Floor plan", "click a room to list its files")}
          <div class="viz" id="floor"></div>
        </section>
      </div>
      <div class="grid g-2" id="plan-low">
        <section class="detail">
          ${detailTitle(4, "S-01", "Revision schedule", "latest commits")}
          <table class="schedule compact">
            <thead><tr><th>Rev</th><th>Date</th><th>Description</th><th>By</th></tr></thead>
            <tbody>${s.recent.map((c) => `<tr><td class="mono">${esc(c.hash.slice(0, 7))}</td><td class="mono">${day(c.when)}</td><td>${esc(c.subject)}</td><td><a href="${authorLink(c.author)}">${esc(c.author)}</a></td></tr>`).join("")}</tbody>
          </table>
        </section>
        <section class="detail">
          ${detailTitle(5, "S-03", "Redlined files", "top hotspots")}
          <table class="schedule compact">
            <thead><tr><th>File</th><th class="n">Commits</th><th>Score</th></tr></thead>
            <tbody>${s.hotspots.slice(0, 8).map((f, i) => `<tr data-href="${fileLink(f.path)}"><td class="path">${i < 5 ? `<span class="delta">${i + 1}</span>` : ""}${path(f.path)}</td><td class="n">${f.commits}</td><td>${dim(f.hotspot, maxHot, i < 5)}</td></tr>`).join("")}</tbody>
          </table>
        </section>
      </div>`;
    return mount(html, (root) => {
      V.floorplan($("#floor", root), files, { onPick: (dir) => { state.q = dir === "(root)" ? "" : dir + "/"; location.hash = "#/hotspots"; } });
    });
  }

  /* ---------- S-02 code city ---------- */
  async function city(_, quiet) {
    if (quiet && state.cityCtl) return null;
    const data = await api("/api/city");
    if (!data.buildings.length) return `<div class="empty">No files to build yet</div>`;
    const html = `
      <div class="sheet-head">
        <h1><small>Isometric projection</small>Code city</h1>
        <p>Every file is a building on its directory's block. Footprint grows with how often the file changed, height with its size. Red buildings are the worst hotspots; dashed outlines belong to owners who have gone quiet. Drag the slider to watch the city get built.</p>
      </div>
      <div class="city-wrap">
        <span class="city-note">${data.buildings.length} of ${data.total} files drawn</span>
        <canvas id="city" aria-label="Isometric city of files; use the hotspot sheet for a table"></canvas>
        <div class="city-bar">
          <button type="button" class="btn" id="play">Build</button>
          <input type="range" id="snap" min="0" max="${data.times.length - 1}" value="${data.times.length - 1}" aria-label="Point in history">
          <output id="snap-out">${day(data.times[data.times.length - 1])}</output>
          <div class="legend">
            <span><i></i>file</span>
            <span><i class="l-red"></i>hotspot</span>
            <span><i class="l-dash"></i>orphaned</span>
            <span><i class="l-fill"></i>block = directory</span>
          </div>
        </div>
      </div>
      <p class="foot-note">Change notices pulse a red ring around the buildings they touch. Click a building for its detail sheet.</p>`;
    return mount(html, (root) => {
      const ctl = V.city($("#city", root), data, { onPick: (p) => { location.hash = fileLink(p); } });
      state.cityCtl = ctl;
      const slider = $("#snap", root), out = $("#snap-out", root);
      slider.addEventListener("input", () => { ctl.stop(); ctl.setSnap(Number(slider.value)); out.textContent = day(data.times[Number(slider.value)]); });
      $("#play", root).addEventListener("click", () => {
        ctl.play((i) => { slider.value = i; out.textContent = day(data.times[i]); });
      });
    });
  }

  /* ---------- S-03 hotspots ---------- */
  async function hotspots(_, quiet) {
    const q = new URLSearchParams({ sort: state.sort, limit: "5000" });
    if (state.q) q.set("q", state.q);
    const files = await api("/api/files?" + q);
    const all = state.q ? await api("/api/files?limit=5000") : files;
    const maxHot = Math.max(0.001, ...all.map((f) => f.hotspot));
    const rank = new Map(all.slice().sort((a, b) => b.hotspot - a.hotspot).slice(0, 5).map((f, i) => [f.path, i + 1]));
    const rows = files.slice(0, 300).map((f) => `
      <tr data-href="${fileLink(f.path)}">
        <td class="path">${rank.has(f.path) ? `<span class="delta">${rank.get(f.path)}</span>` : ""}${path(f.path)}</td>
        <td class="n">${f.commits}</td>
        <td class="n">${fmt(f.lines)}</td>
        <td class="n">${fmt(f.churn)}</td>
        <td>${esc(f.owner)} <span class="muted mono">${(f.owner_share * 100).toFixed(0)}%</span>${f.orphaned ? ' <span class="red mono">gone</span>' : ""}</td>
        <td class="n${f.bus_factor === 1 ? " red" : ""}">${f.bus_factor}</td>
        <td class="mono">${day(f.last)}</td>
        <td>${dim(f.hotspot, maxHot, rank.has(f.path))}</td>
      </tr>`).join("");
    const sortBtn = (key, label, cls) => `<th class="${cls || ""}"><button type="button" data-sort="${key}"${state.sort === key ? ' aria-sort="descending"' : ""}>${label}</button></th>`;
    const html = `
      <div class="sheet-head">
        <h1><small>Door and window schedule, for code</small>Hotspots</h1>
        <div class="tools">
          <label class="field">Find <input type="search" id="q" value="${esc(state.q)}" placeholder="path or owner"></label>
        </div>
      </div>
      <div class="grid g-wide">
        <section class="detail bare">
          <div class="scroll">
            <table class="schedule" id="hot-table">
              <thead><tr>${sortBtn("path", "File")}${sortBtn("commits", "Commits", "n")}${sortBtn("lines", "Lines", "n")}${sortBtn("churn", "Churn", "n")}<th>Owner</th><th class="n">Knowers</th>${sortBtn("age", "Last")}${sortBtn("hotspot", "Hotspot")}</tr></thead>
              <tbody>${rows || '<tr><td colspan="8" class="empty">Nothing matches</td></tr>'}</tbody>
            </table>
          </div>
          <p class="foot-note">${files.length} files${state.q ? ` matching "${esc(state.q)}"` : ""}. Hotspot = change frequency x square root of size, both relative to the largest. Knowers = people needed to cover 80% of the file's churn.</p>
        </section>
        <section class="detail corner">
          ${detailTitle(1, "S-03", "Survey", "commits against lines")}
          <div class="viz" id="scatter"></div>
          <p class="foot-note">Files in the hatched zone are big and keep changing: refactoring them pays back first.</p>
        </section>
      </div>`;
    return mount(html, (root) => {
      V.scatter($("#scatter", root), all, { onPick: (p) => { location.hash = fileLink(p); } });
      root.querySelectorAll("[data-sort]").forEach((b) => b.addEventListener("click", () => { state.sort = b.dataset.sort; route(true); }));
      const input = $("#q", root);
      let t = 0;
      input.addEventListener("input", () => {
        clearTimeout(t);
        t = setTimeout(async () => { state.q = input.value.trim(); await route(true); const i = $("#q"); if (i) { i.focus(); i.setSelectionRange(i.value.length, i.value.length); } }, 250);
      });
      if (!quiet && state.q) input.focus();
    });
  }

  /* ---------- S-04 coupling ---------- */
  async function coupling() {
    const pairs = await api("/api/coupling");
    const html = `
      <div class="sheet-head">
        <h1><small>Wiring diagram</small>Change coupling</h1>
        <p>Two files are wired together when they keep changing in the same commits. Thick wires share many commits; red wires change together at least half of the time, which usually means a hidden dependency.</p>
      </div>
      <section class="detail corner">
        ${detailTitle(1, "S-04", "Wiring", `${Math.min(36, pairs.length)} strongest of ${pairs.length}`)}
        <div class="viz" id="wires"></div>
      </section>
      <section class="detail bare">
        ${detailTitle(2, "S-04", "Circuit schedule")}
        <div class="scroll">
          <table class="schedule">
            <thead><tr><th class="n">Shared</th><th class="n">Degree</th><th>File</th><th>Changes with</th></tr></thead>
            <tbody>${pairs.slice(0, 120).map((p) => `<tr><td class="n">${p.shared}</td><td class="n${p.degree >= 0.5 ? " red" : ""}">${(p.degree * 100).toFixed(0)}%</td><td class="path"><a href="${fileLink(p.a)}">${path(p.a)}</a></td><td class="path"><a href="${fileLink(p.b)}">${path(p.b)}</a></td></tr>`).join("") || '<tr><td colspan="4" class="empty">No coupled files yet</td></tr>'}</tbody>
          </table>
        </div>
      </section>`;
    return mount(html, (root) => {
      V.wiring($("#wires", root), pairs, { onPick: (p) => { location.hash = fileLink(p); } });
    });
  }

  /* ---------- S-05 knowledge ---------- */
  async function owners() {
    const [s, files] = await Promise.all([api("/api/summary"), api("/api/files?limit=5000&sort=lines")]);
    const orphans = files.filter((f) => f.orphaned);
    const lonely = files.filter((f) => f.bus_factor === 1 && !f.orphaned && f.lines >= 100).slice(0, 15);
    const weekly = (name) => s.weeks.map((w) => w.by_author[name] || 0);
    const html = `
      <div class="sheet-head">
        <h1><small>Who holds what</small>Knowledge map</h1>
        <p>Ownership is each person's share of a file's churn. When the person who owns a file stops committing, nobody on the team really knows it any more.</p>
      </div>
      <div class="grid g-3 g-own">
        <section class="detail corner">
          ${detailTitle(1, "S-05", "Notes")}
          <ol class="notes">
            <li class="${s.bus_factor <= 2 ? "red" : ""}"><span><b>${s.bus_factor}</b>bus factor<small>fewest people who own half of the files</small></span></li>
            <li><span><b>${s.active_authors}/${s.authors}</b>authors still active</span></li>
            <li class="${orphans.length ? "red" : ""}"><span><b>${orphans.length}</b>orphaned files<small>${fmt(orphans.reduce((a, f) => a + f.lines, 0))} lines without an active owner</small></span></li>
          </ol>
        </section>
        <section class="detail">
          ${detailTitle(2, "S-05", "Orphaned files", "owner silent past the stale window")}
          <div class="scroll">
            <table class="schedule compact">
              <thead><tr><th>File</th><th>Owner</th><th class="n">Lines</th><th>Last touched</th></tr></thead>
              <tbody>${orphans.slice(0, 40).map((f) => `<tr data-href="${fileLink(f.path)}"><td class="path">${path(f.path)}</td><td class="red">${esc(f.owner)}</td><td class="n">${fmt(f.lines)}</td><td class="mono">${day(f.last)}</td></tr>`).join("") || '<tr><td colspan="4" class="empty">Every file has an active owner</td></tr>'}</tbody>
            </table>
          </div>
        </section>
        <section class="detail">
          ${detailTitle(3, "S-05", "Single knower", "one person, 100+ lines")}
          <table class="schedule compact">
            <thead><tr><th>File</th><th>Only</th></tr></thead>
            <tbody>${lonely.map((f) => `<tr data-href="${fileLink(f.path)}"><td class="path">${path(f.path)}</td><td>${esc(f.owner)}</td></tr>`).join("") || '<tr><td colspan="2" class="empty">None</td></tr>'}</tbody>
          </table>
        </section>
      </div>
      <h2 class="detail-title">${bubble(4, "S-05")}People</h2>
      <div class="people">
        ${s.people.map((a, i) => `
          <a class="person${a.active ? "" : " gone"}" href="${authorLink(a.name)}">
            <h3>${esc(a.name)}</h3>
            <div class="meta">${day(a.first)} to ${day(a.last)}</div>
            <div class="viz" data-spark="${i}"></div>
            <div class="stats"><span><b>${a.commits}</b> commits</span><span><b>${a.owned}</b> owned</span><span><b>${a.active_days}</b> days</span></div>
          </a>`).join("")}
      </div>`;
    return mount(html, (root) => {
      root.querySelectorAll("[data-spark]").forEach((n) => V.spark(n, weekly(s.people[Number(n.dataset.spark)].name)));
    });
  }

  /* ---------- S-06 elevation ---------- */
  async function timeline() {
    const [t, s] = await Promise.all([api("/api/timeline"), api("/api/summary")]);
    const hours = new Array(24).fill(0), wd = new Array(7).fill(0);
    for (const a of s.people) { a.hours.forEach((v, i) => { hours[i] += v; }); a.weekdays.forEach((v, i) => { wd[i] += v; }); }
    const maxWd = Math.max(1, ...wd);
    const days = ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"];
    const html = `
      <div class="sheet-head">
        <h1><small>Front elevation, one column per week</small>Elevation</h1>
        <p>Weekly commits stacked by author, with the five busiest people drawn in their own hatch. The dashed red datum is the average week.</p>
      </div>
      <section class="detail corner">
        ${detailTitle(1, "S-06", "Elevation", `${t.weeks.length} weeks`)}
        <div class="viz" id="elev"></div>
      </section>
      <div class="grid g-2">
        <section class="detail">
          ${detailTitle(2, "S-06", "Survey grid", "commits per day, last year")}
          <div class="viz" id="survey"></div>
        </section>
        <section class="detail">
          ${detailTitle(3, "S-06", "Scale rule", "commits by hour, local to each author")}
          <div class="viz" id="ruler"></div>
          <table class="schedule compact">
            <thead><tr><th>Day</th><th class="n">Commits</th><th></th></tr></thead>
            <tbody>${wd.map((v, i) => `<tr><td>${days[i]}</td><td class="n">${v}</td><td>${dim(v, maxWd, i >= 5 && v > maxWd * 0.3)}</td></tr>`).join("")}</tbody>
          </table>
        </section>
      </div>`;
    return mount(html, (root) => {
      V.elevation($("#elev", root), t.weeks, s.people);
      V.survey($("#survey", root), t.calendar);
      V.ruler($("#ruler", root), hours);
    });
  }

  /* ---------- D-01 file ---------- */
  async function fileSheet(p) {
    const f = await api("/api/file?path=" + encodeURIComponent(p));
    const maxTouch = Math.max(1, ...f.touches.map((t) => t.added + t.deleted));
    const html = `
      <div class="sheet-head">
        <h1><small>${esc(V.district(f.path))}</small>${esc(V.base(f.path))}</h1>
        <div class="tools"><a class="btn" href="#/hotspots">Back to schedule</a></div>
      </div>
      <div class="grid g-wide">
        <div class="grid">
          <section class="detail corner">
            ${detailTitle(1, "D-01", "Section through time", "estimated lines")}
            <div class="viz" id="profile"></div>
          </section>
          <section class="detail bare">
            ${detailTitle(2, "D-01", "Revision schedule", `${f.touches.length} changes`)}
            <div class="scroll">
              <table class="schedule compact">
                <thead><tr><th>Rev</th><th>Date</th><th>Description</th><th>By</th><th class="n">+/-</th><th></th></tr></thead>
                <tbody>${f.touches.map((t) => `<tr><td class="mono">${esc(t.hash.slice(0, 7))}</td><td class="mono">${day(t.when)}</td><td>${esc(t.subject)}</td><td><a href="${authorLink(t.author)}">${esc(t.author)}</a></td><td class="n">+${t.added}/-${t.deleted}</td><td>${dim(t.added + t.deleted, maxTouch)}</td></tr>`).join("")}</tbody>
              </table>
            </div>
          </section>
        </div>
        <div class="grid">
          <section class="detail">
            ${detailTitle(3, "D-01", "Specification")}
            <dl class="kv">
              <dt>Path</dt><dd>${esc(f.path)}</dd>
              <dt>Lines</dt><dd>${fmt(f.lines)}</dd>
              <dt>Commits</dt><dd>${f.commits}</dd>
              <dt>Churn</dt><dd>+${fmt(f.added)} / -${fmt(f.deleted)}</dd>
              <dt>Hotspot</dt><dd class="${f.hotspot >= 0.5 ? "red" : ""}">${f.hotspot.toFixed(3)}</dd>
              <dt>Knowers</dt><dd class="${f.bus_factor === 1 ? "red" : ""}">${f.bus_factor}</dd>
              <dt>Created</dt><dd>${day(f.first)}</dd>
              <dt>Last change</dt><dd>${day(f.last)} (${ago(f.last)})</dd>
              ${f.renamed && f.renamed.length ? `<dt>Formerly</dt><dd>${f.renamed.map(esc).join("<br>")}</dd>` : ""}
            </dl>
          </section>
          <section class="detail">
            ${detailTitle(4, "D-01", "Ownership")}
            ${shareBar(f.authors)}
            ${f.orphaned ? `<p class="red mono">The owner has not committed within the stale window.</p>` : ""}
          </section>
          <section class="detail">
            ${detailTitle(5, "D-01", "Wired to", "changes with")}
            <div class="chips">${f.coupled.map((c) => { const o = c.a === f.path ? c.b : c.a; return `<a class="chip${c.degree >= 0.5 ? " red" : ""}" href="${fileLink(o)}">${esc(o)} ${(c.degree * 100).toFixed(0)}%</a>`; }).join("") || '<span class="muted mono">No coupled files</span>'}</div>
          </section>
        </div>
      </div>`;
    return mount(html, (root) => V.profile($("#profile", root), f.snap, f.times));
  }

  /* ---------- D-02 author ---------- */
  async function authorSheet(name) {
    const a = await api("/api/author?name=" + encodeURIComponent(name));
    const html = `
      <div class="sheet-head">
        <h1><small>${a.active ? "Active contributor" : "Departed: no commits within the stale window"}</small>${esc(a.name)}</h1>
        <div class="tools"><a class="btn" href="#/owners">Back to knowledge map</a></div>
      </div>
      <div class="grid g-wide">
        <div class="grid">
          <section class="detail corner">
            ${detailTitle(1, "D-02", "Weekly output")}
            <div class="viz" id="aspark"></div>
          </section>
          <section class="detail bare">
            ${detailTitle(2, "D-02", "Owned files", `${a.owned} in total`)}
            <div class="scroll">
              <table class="schedule compact">
                <thead><tr><th>File</th><th class="n">Lines</th><th class="n">Share</th><th class="n">Others who know it</th></tr></thead>
                <tbody>${a.owns.map((f) => `<tr data-href="${fileLink(f.path)}"><td class="path">${f.orphaned ? '<span class="delta">!</span>' : ""}${path(f.path)}</td><td class="n">${fmt(f.lines)}</td><td class="n">${(f.owner_share * 100).toFixed(0)}%</td><td class="n${f.bus_factor === 1 ? " red" : ""}">${f.bus_factor - 1}</td></tr>`).join("") || '<tr><td colspan="4" class="empty">Owns nothing outright</td></tr>'}</tbody>
              </table>
            </div>
          </section>
        </div>
        <div class="grid">
          <section class="detail">
            ${detailTitle(3, "D-02", "Record")}
            <dl class="kv">
              <dt>Email</dt><dd>${esc(a.email)}</dd>
              <dt>Commits</dt><dd>${a.commits}</dd>
              <dt>Lines</dt><dd>+${fmt(a.added)} / -${fmt(a.deleted)}</dd>
              <dt>Files touched</dt><dd>${a.files}</dd>
              <dt>Active days</dt><dd>${a.active_days}</dd>
              <dt>First</dt><dd>${day(a.first)}</dd>
              <dt>Last</dt><dd class="${a.active ? "" : "red"}">${day(a.last)} (${ago(a.last)})</dd>
            </dl>
          </section>
          <section class="detail">
            ${detailTitle(4, "D-02", "Scale rule", "commits by hour")}
            <div class="viz" id="aruler"></div>
          </section>
          <section class="detail">
            ${detailTitle(5, "D-02", "Also knows", "10%+ of files owned by others")}
            <div class="chips">${a.knows.map((f) => `<a class="chip" href="${fileLink(f.path)}">${esc(f.path)}</a>`).join("") || '<span class="muted mono">Nothing beyond owned files</span>'}</div>
          </section>
        </div>
      </div>`;
    return mount(html, (root) => {
      V.spark($("#aspark", root), a.weekly, 620, 120);
      V.ruler($("#aruler", root), a.hours);
    });
  }

  /* ---------- live change notices ---------- */
  let refreshTimer = 0;
  function connect() {
    const live = $("#live");
    const es = new EventSource("/api/stream" + (token ? "?token=" + encodeURIComponent(token) : ""));
    es.addEventListener("hello", (e) => {
      live.classList.add("on");
      live.querySelector("em").textContent = "live";
      const d = JSON.parse(e.data);
      if (d.head) state.head = d.head;
    });
    es.addEventListener("commit", (e) => {
      const u = JSON.parse(e.data);
      state.head = u.head;
      $("#tb-rev").textContent = u.head.slice(0, 7);
      if (!u.latest) return;
      const c = u.latest;
      const ecn = $("#tb-ecn");
      ecn.querySelector("b").textContent = `${c.hash.slice(0, 7)} ${c.author}: ${c.subject}`;
      ecn.classList.add("fresh");
      setTimeout(() => ecn.classList.remove("fresh"), 4000);
      const toast = $("#ecn");
      toast.innerHTML = `<b>Change notice ${esc(c.hash.slice(0, 7))}</b>${esc(c.subject)}<br><span>${esc(c.author)} touched ${c.changes.length} file${c.changes.length === 1 ? "" : "s"}</span>`;
      toast.hidden = false;
      clearTimeout(state.lastECN);
      state.lastECN = setTimeout(() => { toast.hidden = true; }, 4500);
      if (state.cityCtl) state.cityCtl.pulse(c.changes.map((ch) => ch.path));
      clearTimeout(refreshTimer);
      refreshTimer = setTimeout(() => {
        const name = location.hash.replace(/^#\/?/, "").split("/")[0];
        // Typing in the search box must not be interrupted by a refresh.
        if (name === "hotspots" && document.activeElement && document.activeElement.id === "q") return;
        route(true);
      }, 800);
    });
    es.onerror = () => {
      live.classList.remove("on");
      live.querySelector("em").textContent = "offline";
    };
  }

  /* ---------- print mode ---------- */
  const printBtn = $("#print-mode");
  function applyPrint(mode) {
    if (mode === "white") document.documentElement.dataset.print = "white";
    else delete document.documentElement.dataset.print;
    printBtn.setAttribute("aria-pressed", String(mode === "white"));
    printBtn.textContent = mode === "white" ? "Blueprint" : "Whiteprint";
  }
  let print = "blue";
  try { print = localStorage.getItem("gitpulse-print") || "blue"; } catch (e) { /* storage blocked */ }
  if (params.get("print")) print = params.get("print");
  applyPrint(print);
  printBtn.addEventListener("click", () => {
    print = print === "white" ? "blue" : "white";
    try { localStorage.setItem("gitpulse-print", print); } catch (e) { /* storage blocked */ }
    applyPrint(print);
    if (state.cityCtl) state.cityCtl.repaint();
    route(true);
  });

  /* ---------- start ---------- */
  async function start() {
    try {
      state.meta = await api("/api/meta");
      $("#repo-name").textContent = state.meta.name + (state.meta.mode === "demo" ? " (demo)" : "");
      $("#tb-project").textContent = state.meta.name;
      state.head = (await api("/api/summary")).head;
    } catch (err) {
      voidSheet(err);
      return;
    }
    window.addEventListener("hashchange", () => route(false));
    await route(false);
    connect();
  }
  start();
})();
