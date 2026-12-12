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
    home.focus({ preventScroll: true });
    apps.showPopover({ source: home });
    apps.querySelector("a").focus();
  }

  document.addEventListener("keydown", e => {
    cancel();
    if (e.key !== "ArrowDown" || modified(e) || e.defaultPrevented) return;
    const home = e.target.closest(trigger);
    if (!home || !links()) return;
    e.preventDefault();
    open(home);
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
    const home = press?.home ?? pending?.home;
    if (home && e.target.contains(home)) cancel();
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
