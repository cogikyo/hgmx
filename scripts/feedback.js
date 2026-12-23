(() => {
  const installed = Symbol.for("hgmx.feedback");
  if (document[installed]) return;
  document[installed] = true;

  const latest = new WeakMap();
  const swapFocus = new WeakMap();

  const isLocalGet = (ctx) => {
    const req = ctx?.request;
    if (!req || (req.method ?? "GET").toUpperCase() !== "GET") return false;
    const h = req.headers;
    return !(h && (h["HX-Boosted"] || h["HX-History-Restore-Request"]));
  };

  const regionOf = (ctx) => {
    const t = ctx?.target;
    if (!(t instanceof Element)) return null;
    return t.matches("[data-feedback-region]") ? t : t.closest("[data-feedback-region]");
  };

  const own = (region, selector) => {
    for (const el of region.querySelectorAll(selector)) {
      if (el.closest("[data-feedback-region]") === region) return el;
    }
    return null;
  };

  const waits = (region) =>
    [...region.querySelectorAll('[data-ui="blank"][data-state="wait"]')].filter(
      (el) => el.closest("[data-feedback-region]") === region,
    );

  const visible = (el) => {
    if (!(el instanceof HTMLElement) || !el.isConnected || el.hidden || el.closest("[hidden]")) return false;
    const pop = el.closest("[popover]");
    if (pop && !pop.matches(":popover-open")) return false;
    return el.getClientRects().length > 0;
  };

  const escapeAttr = (value) =>
    typeof CSS !== "undefined" && typeof CSS.escape === "function"
      ? CSS.escape(value)
      : value.replace(/["\\]/g, "\\$&");

  const setLost = (region, show) => {
    const lost = own(region, "[data-feedback-lost]");
    if (!lost) return;
    if (!show && document.activeElement instanceof HTMLElement && lost.contains(document.activeElement)) {
      const fallback = own(region, "[data-feedback-focus]");
      if (visible(fallback)) fallback.focus({ preventScroll: true });
    }
    lost.hidden = !show;
    for (const el of waits(region)) el.hidden = show;
    if (show) {
      const status = own(region, "[data-feedback-status]");
      const msg = lost.querySelector("strong")?.textContent?.trim() ?? "";
      if (status && msg && msg !== status.textContent) status.textContent = msg;
    }
  };

  const setPending = (region, busy) => {
    if (busy) region.setAttribute("aria-busy", "true");
    else region.removeAttribute("aria-busy");
    const pending = own(region, "[data-feedback-pending]");
    if (pending) pending.hidden = !busy || waits(region).length > 0;
  };

  const announce = (region, target) => {
    const status = own(region, "[data-feedback-status]");
    if (!status) return;
    const msgEl = target.matches("[data-feedback-message]")
      ? target
      : target.querySelector("[data-feedback-message]");
    const msg = msgEl?.getAttribute("data-feedback-message") ?? "";
    if (msg && msg !== status.textContent) status.textContent = msg;
  };

  document.addEventListener("htmx:before:request", (e) => {
    const ctx = e.detail?.ctx;
    if (!isLocalGet(ctx)) return;
    const region = regionOf(ctx);
    if (!region) return;

    latest.set(region, ctx);
    setLost(region, false);
    setPending(region, true);
  });

  document.addEventListener("htmx:after:request", (e) => {
    const ctx = e.detail?.ctx;
    if (!isLocalGet(ctx)) return;
    const region = regionOf(ctx);
    if (!region) return;

    if (latest.get(region) !== ctx) {
      e.preventDefault();
      return;
    }

    const status = ctx.response?.status ?? 0;
    if (status < 200 || status >= 400) {
      e.preventDefault();
      setLost(region, true);
    }
  });

  document.addEventListener("htmx:before:swap", (e) => {
    const ctx = e.detail?.ctx;
    if (!isLocalGet(ctx)) return;
    const region = regionOf(ctx);
    if (!region || latest.get(region) !== ctx) return;
    const target = ctx.target instanceof Element ? ctx.target : region;
    const active = document.activeElement;
    if (!(active instanceof HTMLElement) || !target.contains(active)) return;
    const pop = active.closest("[popover]");
    swapFocus.set(ctx, {
      active,
      id: active.id,
      action: active.getAttribute("data-feedback-action") ?? "",
      popoverId: pop && target.contains(pop) ? pop.id : "",
    });
  });

  document.addEventListener("htmx:after:swap", (e) => {
    const ctx = e.detail?.ctx;
    if (!isLocalGet(ctx)) return;
    const region = regionOf(ctx);
    if (!region || latest.get(region) !== ctx) return;
    const target = ctx.target instanceof Element ? ctx.target : region;
    announce(region, target);

    const saved = swapFocus.get(ctx);
    if (!saved) return;
    swapFocus.delete(ctx);
    if (visible(saved.active)) return;

    let next = null;
    if (saved.id) {
      const byId = region.querySelector(`#${escapeAttr(saved.id)}`);
      if (visible(byId)) next = byId;
    }
    if (!next && saved.action) {
      const byAction = region.querySelector(`[data-feedback-action="${escapeAttr(saved.action)}"]`);
      if (visible(byAction)) next = byAction;
    }
    if (!next && saved.popoverId) {
      const invoker = region.querySelector(`[popovertarget="${escapeAttr(saved.popoverId)}"]`);
      if (visible(invoker)) next = invoker;
    }
    if (!next) {
      const fallback = own(region, "[data-feedback-focus]");
      if (visible(fallback)) next = fallback;
    }
    if (next) next.focus({ preventScroll: true });
  });

  document.addEventListener("htmx:error", (e) => {
    const ctx = e.detail?.ctx;
    if (!isLocalGet(ctx)) return;
    const region = regionOf(ctx);
    if (!region) return;
    if (latest.get(region) !== ctx) return;
    setLost(region, true);
  });

  document.addEventListener("htmx:finally:request", (e) => {
    const ctx = e.detail?.ctx;
    if (!isLocalGet(ctx)) return;
    const region = regionOf(ctx);
    if (!region) return;
    if (latest.get(region) === ctx) setPending(region, false);
  });
})();
