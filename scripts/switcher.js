(() => {
  const installed = Symbol.for("hgmx.switcher");
  if (document[installed] || !HTMLElement.prototype.showPopover) return;
  document[installed] = true;

  const trigger = 'a[aria-controls="hgmx-switcher"]';
  const links = () => document.getElementById("hgmx-switcher");
  const modified = e => e.ctrlKey || e.metaKey || e.shiftKey || e.altKey;
  let pending, press;

  function cancel() {
    clearTimeout(pending?.timer);
    pending = null;
    if (press) {
      clearTimeout(press.timer);
      press.consumed = true;
    }
  }

  function open(home) {
    cancel();
    const apps = links();
    if (!home.isConnected || !apps) return;
    home.focus({ preventScroll: true, focusVisible: false });
    apps.showPopover({ source: home });
    return apps;
  }

  document.addEventListener("keydown", e => {
    cancel();
    const down = e.key === "ArrowDown";
    if ((!down && e.key !== "ArrowUp") || modified(e) || e.defaultPrevented) return;
    const link = e.target.closest("a");
    if (!link) return;
    if (down && link.matches(trigger)) {
      const apps = open(link);
      if (!apps) return;
      e.preventDefault();
      apps.querySelector("a").focus();
      return;
    }
    if (link.parentElement !== links()) return;
    e.preventDefault();
    const next = down ? link.nextElementSibling : link.previousElementSibling;
    next?.focus();
  });

  document.addEventListener("pointerdown", e => {
    const home = e.target.closest(trigger);
    const second = pending?.home === home;
    cancel();
    if (!e.isPrimary) return;
    press = null;
    if (!home || !links() || e.button !== 0 || modified(e)) return;
    press = { home, second, start: e };
    if (e.pointerType === "touch") {
      press.timer = setTimeout(() => open(home), 450);
    }
  }, true);

  document.addEventListener("pointermove", e => {
    const start = press?.start;
    if (start?.pointerId !== e.pointerId || !e.buttons) return;
    if (Math.hypot(e.clientX - start.clientX, e.clientY - start.clientY) > 10) cancel();
  }, true);

  document.addEventListener("pointerup", e => {
    if (press?.start.pointerId === e.pointerId) clearTimeout(press.timer);
  }, true);

  document.addEventListener("contextmenu", e => {
    if (press?.start.pointerType === "touch" && press.home.contains(e.target)) e.preventDefault();
  }, true);

  document.addEventListener("touchend", e => {
    if (press?.consumed && press.home.contains(e.target) && e.cancelable) e.preventDefault();
  }, { capture: true, passive: false });

  document.addEventListener("click", e => {
    const current = press;
    press = null;
    cancel();
    if (e.altKey && e.target.closest(trigger)) e.stopPropagation();
    if (!current || !e.detail || e.button !== 0 || modified(e) || e.defaultPrevented) return;
    const { home, second, start, consumed } = current;
    if (!home.contains(e.target) && !(consumed && links()?.contains(e.target))) return;
    if (!consumed && start.pointerType === "touch") return;
    e.preventDefault();
    e.stopImmediatePropagation();
    if (consumed) return;
    if (second) return open(home);
    if (e.detail > 2) return;

    const from = location.href;
    const href = home.href;
    const timer = setTimeout(() => {
      pending = null;
      if (location.href === from && home.isConnected && home.matches(trigger) && home.href === href) home.click();
    }, 320);
    pending = { home, timer };
  }, true);

  function reset() {
    cancel();
    const apps = links();
    if (apps?.matches(":popover-open")) apps.hidePopover();
  }

  document.addEventListener("scroll", e => {
    if (e.target === document || e.target.querySelector(trigger)) reset();
  }, true);
  for (const event of ["pointercancel", "dragstart", "submit"]) {
    document.addEventListener(event, cancel, true);
  }
  for (const event of ["htmx:before:request", "htmx:before:swap"]) {
    document.addEventListener(event, e => {
      const headers = e.detail.ctx.request.headers;
      if (headers["HX-Boosted"] || headers["HX-History-Restore-Request"]) reset();
    });
  }
  window.addEventListener("popstate", reset);
  window.addEventListener("pagehide", reset);
  window.navigation?.addEventListener("navigate", reset);
})();
