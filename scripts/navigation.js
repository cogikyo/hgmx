(() => {
  const installed = Symbol.for("hgmx.navigation.parts");
  if (document[installed]) return;
  document[installed] = true;

  const commands = '[data-ui="commands"]';
  const request = `${commands} :is(input, form)`;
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
    const links = [...search.querySelectorAll("#hgmx-command-results:not([hidden]) a")];
    if (!links.length) return;
    event.preventDefault();
    const choices = [search.querySelector("input"), ...links];
    const next = choices.indexOf(event.target) + (event.key === "ArrowDown" ? 1 : -1);
    choices.at(next % choices.length).focus();
  });

  if (!window.htmx) return;

  const drafts = new WeakMap();
  const values = new WeakMap();
  function state(search, message) {
    search.querySelector('[role="status"]').textContent = message;
    search.querySelector("#hgmx-command-results").hidden = Boolean(message);
  }

  function start(event) {
    const search = event.target.closest(commands);
    if (!search) return;
    if (event.type === "input") {
      const input = event.target;
      if (values.get(input) === input.value) return;
      values.set(input, input.value);
    }
    if (event.type === "submit" && drafts.get(search)?.type === "submit") {
      event.preventDefault();
      event.stopPropagation();
      return;
    }
    drafts.set(search, event);
    state(search, "Searching…");
  }
  document.addEventListener("input", start, true);
  document.addEventListener("submit", start, true);

  document.addEventListener("htmx:config:request", (event) => {
    const { ctx } = event.detail;
    if (ctx.sourceElement.matches(request)) ctx.request.timeout = 8000;
  });

  document.addEventListener("htmx:before:request", (event) => {
    const { ctx } = event.detail;
    const source = ctx.sourceElement;
    if (source.matches(request)) {
      if (drafts.get(source.closest(commands)) !== ctx.sourceEvent) event.preventDefault();
      return;
    }
    const headers = ctx.request.headers;
    if (headers["HX-Boosted"] || headers["HX-History-Restore-Request"]) {
      const search = document.querySelector(commands);
      if (search && drafts.delete(search)) state(search, "Search interrupted. Press Search to retry.");
    }
  });

  document.addEventListener("htmx:after:request", (event) => {
    const { ctx } = event.detail;
    const source = ctx.sourceElement;
    if (!source.matches(request)) return;
    const search = source.closest(commands);
    if (drafts.get(search) !== ctx.sourceEvent) {
      event.preventDefault();
      return;
    }
    if (ctx.hx.redirect) return;
    if ([401, 403, 404].includes(ctx.response.status)) {
      search.querySelector("#hgmx-command-results").replaceChildren();
    }
    if (ctx.response.status !== 200) event.preventDefault();
  });

  document.addEventListener("htmx:finally:request", (event) => {
    const { ctx } = event.detail;
    const search = ctx.sourceElement.closest(commands);
    if (!search?.isConnected || drafts.get(search) !== ctx.sourceEvent) return;
    drafts.delete(search);
    const ready = ctx.status === "swapped" && search.querySelector("#hgmx-command-items");
    state(search, ready ? "" : "Search failed. Press Search to retry.");
  });
})();
