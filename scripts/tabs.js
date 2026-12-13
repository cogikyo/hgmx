(() => {
  const installed = Symbol.for("hgmx.tabs");
  if (document[installed]) return;
  document[installed] = true;

  const NS = "http://www.w3.org/2000/svg";
  const TAB = "#mobile-bookmarks a";
  const ICON = "svg[data-icon]";
  const SELECTED = '#mobile-bookmarks a[aria-current="page"], #mobile-bookmarks a[aria-current="true"]';
  const PHASE = "data-tab-phase";
  const DEFS_ID = "hgmx-tab-defs";
  const PATTERN_ID = "hgmx-tab-sweep";
  const REST_TX = "translate(-62 0)";
  const SWEEP_MS = 480;
  const COOL_MS = 1500;

  const BAYER = [
    [0, 8, 2, 10],
    [12, 4, 14, 6],
    [3, 11, 1, 9],
    [15, 7, 13, 5],
  ];
  const STOPS = [
    [26, 0],
    [35, 1],
    [44, 2],
    [53, 3],
    [62, 0],
  ];
  const TONES = ["base", "coral", "apricot", "wake"];

  const reduce = matchMedia("(prefers-reduced-motion: reduce)");
  const ease = (t) => (t < 0.5 ? 2 * t * t : 1 - (-2 * t + 2) ** 2 / 2);

  let defsEl = null;
  let patternEl = null;
  let latestSeq = 0;
  let activeNav = null;
  let phaseEl = null;
  let phaseGen = 0;
  let sweepRaf = 0;
  let coolTimer = 0;
  let drawer = null;

  function drawerPath(p) {
    const split = 0.4;
    const curl = Math.min(1, p / split);
    const wave = Math.sin(Math.PI * curl);
    const start = 2 + 10 * curl;
    const top = 5.5 - 3.5 * curl;
    const tip = 5.5 + 6.5 * curl;
    const sweep = Math.max(0, (p - split) / (1 - split));
    const angle = sweep ** 1.3 * Math.PI * 1.5;
    const ring =
      `M${start} ${top}C${start + 5.52} ${top + 6 * wave} ` +
      `${16 + 6 * curl} ${tip - 5.52 * curl - 6 * wave} 22 ${tip}` +
      `A10 10 0 ${angle > Math.PI ? 1 : 0} 1 ${12 + 10 * Math.cos(angle)} ${tip + 10 * Math.sin(angle)}`;

    const fold = 1 - (1 - p) ** 3;
    const left = 2 + 6 * fold;
    const right = 24 - left;
    const drop = 4 * wave * Math.sin(2 * Math.PI * curl);
    return (
      ring +
      `M${left} ${12 - 4 * fold + drop}L${right} ${12 + 4 * fold - drop / 2}` +
      `M${left} ${18.5 - 2.5 * fold}L${right} ${18.5 - 10.5 * fold}`
    );
  }

  function bindDrawer() {
    const trigger = document.querySelector("#mobile-bookmarks #mobile-menu-trigger");
    const path = trigger?.querySelector("svg[data-drawer-icon] path");
    const panel = document.getElementById("mobile-menu-expanded");
    if (drawer && drawer.panel === panel && drawer.path === path) return;
    drawer?.observer.disconnect();
    drawer = null;
    if (!path || !panel?.firstElementChild) return;

    let progress = 0;
    let height = 0;
    const draw = (next = height) => {
      const end = Number(trigger.ariaExpanded === "true");
      const target = end ? panel.firstElementChild.offsetHeight : 0;
      const distance = (h) => Math.log1p(Math.abs(target - h) / 8);
      const remaining = distance(next);
      const previous = distance(height);
      height = next;
      if (reduce.matches || !remaining) progress = end;
      else if (remaining < previous) progress = end + (progress - end) * (remaining / previous);
      const d = drawerPath(progress);
      if (path.getAttribute("d") !== d) path.setAttribute("d", d);
    };
    const observer = new ResizeObserver(([entry]) => draw(entry.contentRect.height));
    observer.observe(panel);
    drawer = { observer, panel, path, draw };
  }

  bindDrawer();

  function visible(el) {
    if (!el?.isConnected) return false;
    const r = el.getBoundingClientRect();
    if (r.width <= 0 || r.height <= 0) return false;
    const cs = getComputedStyle(el);
    return cs.display !== "none" && cs.visibility !== "hidden";
  }

  function tabAnchor(el) {
    const a = el?.closest?.(TAB);
    return a && a.querySelector(ICON) && visible(a) ? a : null;
  }

  function selectedTab() {
    for (const a of document.querySelectorAll(SELECTED)) {
      if (a.querySelector(ICON) && visible(a)) return a;
    }
    return null;
  }

  function tabKey(a) {
    return a ? a.getAttribute("href") ?? a.href : null;
  }

  function clearNav() {
    if (!activeNav) return;
    activeNav.cleanup?.();
    activeNav = null;
  }

  function buildPaths() {
    const paths = ["", "", "", ""];
    for (let y = 0; y < 24; y++) {
      let runTone = 0;
      let runStart = 0;
      let runLen = 0;
      const flush = () => {
        if (runTone) paths[runTone] += `M${runStart} ${y}h${runLen}.04v1.04h-${runLen}.04z`;
        runTone = 0;
        runLen = 0;
      };
      for (let c = 0; c < 42; c++) {
        const x = 23 + c;
        const sx = x - (y - 12) * 0.34;
        let tone = 0;
        if (sx > STOPS[0][0] && sx < STOPS[STOPS.length - 1][0]) {
          for (let i = 0; i < STOPS.length - 1; i++) {
            if (sx >= STOPS[i][0] && sx < STOPS[i + 1][0]) {
              const t = (sx - STOPS[i][0]) / (STOPS[i + 1][0] - STOPS[i][0]);
              tone = t > (BAYER[y & 3][c & 3] + 0.5) / 16 ? STOPS[i + 1][1] : STOPS[i][1];
              break;
            }
          }
        }
        if (tone === runTone) {
          if (tone) runLen++;
        } else {
          flush();
          if (tone) {
            runTone = tone;
            runStart = x;
            runLen = 1;
          }
        }
      }
      flush();
    }
    return paths;
  }

  function ensureDefs() {
    if (defsEl?.isConnected && patternEl?.isConnected) return patternEl;
    const existing = document.getElementById(DEFS_ID);
    if (existing) existing.remove();
    const svg = document.createElementNS(NS, "svg");
    svg.id = DEFS_ID;
    svg.setAttribute("aria-hidden", "true");
    svg.setAttribute("focusable", "false");
    svg.setAttribute("hx-morph-skip", "");

    const defs = document.createElementNS(NS, "defs");
    const pat = document.createElementNS(NS, "pattern");
    pat.id = PATTERN_ID;
    pat.setAttribute("patternUnits", "userSpaceOnUse");
    pat.setAttribute("width", "88");
    pat.setAttribute("height", "24");
    pat.setAttribute("patternTransform", REST_TX);

    const base = document.createElementNS(NS, "rect");
    base.setAttribute("width", "88");
    base.setAttribute("height", "24");
    base.setAttribute("data-tab-tone", TONES[0]);
    pat.appendChild(base);

    const paths = buildPaths();
    for (let i = 1; i < TONES.length; i++) {
      if (!paths[i]) continue;
      const p = document.createElementNS(NS, "path");
      p.setAttribute("d", paths[i]);
      p.setAttribute("data-tab-tone", TONES[i]);
      pat.appendChild(p);
    }

    defs.appendChild(pat);
    svg.appendChild(defs);
    document.body.appendChild(svg);
    defsEl = svg;
    patternEl = pat;
    return pat;
  }

  function clearPhase() {
    phaseGen++;
    if (sweepRaf) {
      cancelAnimationFrame(sweepRaf);
      sweepRaf = 0;
    }
    if (coolTimer) {
      clearTimeout(coolTimer);
      coolTimer = 0;
    }
    if (phaseEl) {
      phaseEl.removeAttribute(PHASE);
      phaseEl = null;
    }
    if (patternEl?.isConnected) {
      patternEl.setAttribute("patternTransform", REST_TX);
    }
  }

  function startPending(a) {
    clearPhase();
    if (reduce.matches || !visible(a)) return;
    phaseEl = a;
    a.setAttribute(PHASE, "pending");
    const svg = a.querySelector(ICON);
    if (svg) svg.dispatchEvent(new Event("hovered", { bubbles: true }));
  }

  function startSweep(a) {
    clearPhase();
    if (reduce.matches || document.hidden || !visible(a)) return;
    const pat = ensureDefs();
    const gen = ++phaseGen;
    phaseEl = a;
    pat.setAttribute("patternTransform", REST_TX);
    a.setAttribute(PHASE, "sweep");

    let start = 0;
    const step = (now) => {
      if (gen !== phaseGen) return;
      if (reduce.matches || document.hidden || !a.isConnected || !pat.isConnected) {
        clearPhase();
        return;
      }
      if (!start) start = now;
      const p = Math.min(1, (now - start) / SWEEP_MS);
      const tx = -64 + ease(p) * 64;
      pat.setAttribute("patternTransform", `translate(${tx.toFixed(2)} 0)`);
      if (p < 1) {
        sweepRaf = requestAnimationFrame(step);
        return;
      }
      sweepRaf = 0;
      pat.setAttribute("patternTransform", REST_TX);
      const svg = a.querySelector(ICON);
      if (svg) getComputedStyle(svg).color;
      a.setAttribute(PHASE, "cool");
      coolTimer = setTimeout(() => {
        coolTimer = 0;
        if (gen !== phaseGen) return;
        clearPhase();
      }, COOL_MS + 50);
    };
    sweepRaf = requestAnimationFrame(step);
  }

  window.htmx?.registerExtension?.("tabs", {
    htmx_before_morph_attr: (elt, { attrName, newValue }) =>
      !(attrName === PHASE && newValue === null && elt.matches?.(TAB)),
  });

  document.addEventListener("htmx:before:request", (e) => {
    if (e.defaultPrevented || e.detail?.cancelled) return;
    const ctx = e.detail?.ctx;
    const headers = ctx?.request?.headers;
    if (!headers) return;
    const boosted = Boolean(headers["HX-Boosted"]);
    const restore = Boolean(headers["HX-History-Restore-Request"]);
    if (!boosted && !restore) return;
    const signal = ctx.request.signal;
    if (signal?.aborted) return;
    if (ctx.seq != null) {
      if (ctx.seq <= latestSeq) return;
      latestSeq = ctx.seq;
    }

    const prevKey = tabKey(selectedTab());
    const tab = boosted ? tabAnchor(ctx.sourceElement ?? e.target) : null;
    clearNav();
    const onAbort = () => {
      if (activeNav?.ctx !== ctx) return;
      clearNav();
      clearPhase();
    };
    signal?.addEventListener("abort", onAbort, { once: true });
    activeNav = {
      ctx,
      fromTab: Boolean(tab),
      prevKey,
      swapped: false,
      cleanup: signal ? () => signal.removeEventListener("abort", onAbort) : null,
    };

    if (tab) startPending(tab);
    else clearPhase();
  });

  document.addEventListener("htmx:after:swap", (e) => {
    bindDrawer();
    const ctx = e.detail?.ctx;
    if (!activeNav || activeNav.ctx !== ctx) return;

    const status = ctx.response?.status ?? 200;
    const failed =
      ctx.request?.signal?.aborted ||
      ctx.swap === "none" ||
      status < 200 ||
      status >= 400 ||
      status === 204 ||
      status === 304;
    if (failed) {
      clearPhase();
      return;
    }

    activeNav.swapped = true;
    const next = selectedTab();
    if (!next || reduce.matches) {
      clearPhase();
      return;
    }
    if (activeNav.fromTab || tabKey(next) !== activeNav.prevKey) {
      startSweep(next);
    } else {
      clearPhase();
    }
  });

  document.addEventListener("htmx:finally:request", (e) => {
    const ctx = e.detail?.ctx;
    if (!activeNav || activeNav.ctx !== ctx) return;
    const { swapped } = activeNav;
    clearNav();
    if (!swapped) clearPhase();
  });

  window.addEventListener("pagehide", () => {
    clearNav();
    clearPhase();
  });

  window.addEventListener("pageshow", (e) => {
    if (!e.persisted) return;
    clearNav();
    clearPhase();
    if (reduce.matches) return;
    const next = selectedTab();
    if (next) startSweep(next);
  });

  window.addEventListener("resize", () => {
    if (phaseEl && !visible(phaseEl)) clearPhase();
  });

  document.addEventListener("visibilitychange", () => {
    if (document.hidden && phaseEl && phaseEl.getAttribute(PHASE) !== "pending") clearPhase();
  });

  reduce.addEventListener("change", () => {
    drawer?.draw();
    if (reduce.matches) clearPhase();
  });
})();
