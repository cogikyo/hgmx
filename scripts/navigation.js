(() => {
  const installed = Symbol.for("hgmx.navigation.parts");
  if (document[installed]) return;
  document[installed] = true;

  const commands = '[data-ui="commands"]';
  const more = '[data-ui="navigation"] #mobile-menu-expanded:popover-open';
  const invokers = new WeakMap();

  document.addEventListener("focusin", (event) => {
    const panel = document.querySelector(more);
    if (panel && !event.target.closest("#mobile-bookmarks")) panel.hidePopover();
  });

  matchMedia("(width >= 48rem)").addEventListener("change", (event) => {
    if (event.matches) document.querySelector(more)?.hidePopover();
  });

  document.addEventListener("focusout", ({ target, relatedTarget }) => {
    if (relatedTarget) return;
    const bar = target.closest('[data-ui="navigation"]');
    if (!bar?.isConnected) return;
    const phone = bar.querySelector("#mobile-bookmarks");
    const wasPhone = phone.contains(target);
    if (wasPhone === Boolean(phone.getClientRects().length)) return;
    const visible = wasPhone ? bar.firstElementChild : phone;
    const href = target.href ?? target.popoverTargetElement?.querySelector("a")?.href;
    const link = [...visible.children].find(item => item.href === href);
    (link ?? visible.querySelector("button"))?.focus();
  });

  document.addEventListener("click", (event) => {
    const summary = event.target.closest(`${commands} > summary`);
    if (summary) invokers.delete(summary.parentElement);
  });

  document.addEventListener("keydown", (event) => {
    if (event.defaultPrevented || event.isComposing || event.altKey || event.shiftKey) return;
    if (event.ctrlKey || event.metaKey) {
      if (event.key.toLowerCase() !== "k" || document.querySelector(":modal")) return;
      const search = document.querySelector(commands);
      if (!search) return;
      event.preventDefault();
      if (!search.contains(document.activeElement) && document.activeElement !== document.body) {
        invokers.set(search, document.activeElement);
      }
      search.open = true;
      const input = search.querySelector("input");
      input.focus();
      input.select();
      return;
    }

    const search = event.target.closest(commands);
    if (!search?.open) return;
    if (event.key === "Escape") {
      event.preventDefault();
      search.open = false;
      const invoker = invokers.get(search);
      invokers.delete(search);
      (invoker?.checkVisibility({ visibilityProperty: true }) ? invoker : search.querySelector("summary")).focus();
      return;
    }

    if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return;
    if (!event.target.matches("input, a")) return;
    const links = [...search.querySelectorAll("form:not([data-state]) ~ #hgmx-command-results a")];
    if (!links.length) return;
    event.preventDefault();
    const choices = [search.querySelector("input"), ...links];
    const next = choices.indexOf(event.target) + (event.key === "ArrowDown" ? 1 : -1);
    choices.at(next % choices.length).focus();
  });
})();
