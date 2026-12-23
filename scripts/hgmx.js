{
  let api, latest, vt, vtCtx, vtDone, seq = 0, searchSeq = 0, swappedSeq = 0;
  const searches = new WeakMap();
  const seen = new WeakMap();
  const newest = new WeakMap();
  const timers = new WeakMap();
  const messages = {
    busy: "Searching…",
    failed: "Search failed. Press Search to retry.",
    interrupted: "Search interrupted. Press Search to retry.",
  };
  const navigation = ({ headers }) => headers["HX-Boosted"] || headers["HX-History-Restore-Request"];
  const boostedGet = ({ headers, method }) =>
    headers["HX-Boosted"] && !headers["HX-History-Restore-Request"] && method === "GET";
  const control = ({ hx }) => Boolean(hx?.redirect || hx?.refresh === "true" || hx?.location);
  const clientError = (status) => status >= 400 && status < 500;
  const controlResponse = (res) =>
    clientError(res.status) ||
    Boolean(res.headers.get("HX-Redirect") || res.headers.get("HX-Refresh") === "true" || res.headers.get("HX-Location"));
  const searchForm = (target) => {
    let form = target?.form ?? target?.closest?.("form");
    return form?.isConnected && form.matches("form[data-ui-search]") && form.method === "get" ? form : null;
  };
  const targetElement = (ctx) => {
    let raw = ctx.hx?.retarget || ctx.target;
    let target = typeof raw === "string" ? htmx.find(ctx.sourceElement, raw) : raw;
    return target instanceof Element ? target : null;
  };
  const searchForms = (target) =>
    !target ? [] : target.matches("form[data-ui-search]") ? [target] : target.querySelectorAll("form[data-ui-search]");
  const typedInput = (form) => form?.querySelector("input[hx-get]");
  const show = (form, state = "") => {
    if ((form.dataset.state ?? "") === state) return;
    if (state) form.dataset.state = state;
    else delete form.dataset.state;
    form.querySelector('[role="status"]').textContent = messages[state] ?? "";
  };
  const mark = (form, event) => {
    searches.set(form, searchSeq = ++seq);
    seen.set(event, seq);
  };
  const begin = (form, event) => {
    let search = { form, event, pending: true };
    newest.set(form, search);
    show(form, "busy");
    return search;
  };
  const current = (search) => search.pending && newest.get(search.form) === search;
  const finish = (search, state) => {
    search.pending = false;
    show(search.form, state);
  };
  const admit = (form, event) => {
    let last = newest.get(form);
    if (last?.event === event) return last.pending && last;
    if (last?.pending && last.event.type === "submit" && event.type === "submit") {
      seen.set(event, seq);
      return null;
    }
    if (seen.get(event) < seen.get(last?.event)) return null;
    if (!seen.has(event)) mark(form, event);
    return begin(form, event);
  };
  const markSearch = (event) => {
    let { type, target } = event;
    if (seen.has(event)) return;
    if (type === "change" && !target?.matches?.("select,input[type=checkbox],input[type=radio]")) return;
    let form = searchForm(target);
    if (!form) return;
    mark(form, event);
    if (target !== typedInput(form)) return;
    // htmx has no event for a delayed trigger, so a new timer is the only sign that this edit will send a request.
    let spec = target._htmx?.triggerSpecs.find((spec) => spec.timeout !== timers.get(spec));
    if (!spec) return;
    timers.set(spec, spec.timeout);
    let search = begin(form, event);
    search.unsent = setTimeout(() => current(search) && show(form, "failed"), htmx.parseInterval(spec.delay));
  };
  const superseded = (ctx) => {
    if (searchSeq <= ctx.seq || !boostedGet(ctx.request) || control(ctx) || clientError(ctx.response?.status)) return false;
    for (const form of searchForms(targetElement(ctx))) {
      if ((searches.get(form) ?? 0) > ctx.seq) return true;
    }
    return false;
  };
  const finishTransition = () => {
    let resolve = vtDone;
    vt = vtCtx = vtDone = null;
    resolve?.();
  };

  htmx.registerExtension("stale", {
    init: () => {
      document.addEventListener("input", markSearch);
      document.addEventListener("change", markSearch);
      document.addEventListener("submit", markSearch);
      document.addEventListener("htmx:config:request", (event) => {
        let { search } = event.detail.ctx;
        queueMicrotask(() => event.defaultPrevented && search && current(search) && finish(search, "failed"));
      });
    },
    htmx_config_request: (elt, { ctx }) => {
      let form = searchForm(elt), typed = typedInput(form), event = ctx.sourceEvent;
      let submit = elt === form && event?.type === "submit";
      if (typed && (elt === typed || submit)) {
        let search = admit(form, event);
        if (!search) return false;
        clearTimeout(search.unsent);
        show(form, "busy");
        ctx.search = search;
        ctx.request.timeout = 8000;
      }
      if (!navigation(ctx.request)) return;
      if (submit && !typed && boostedGet(ctx.request)) mark(form, event);
      ctx.seq = ++seq;
    },
    htmx_before_request: (elt, { ctx }) => {
      let { search } = ctx;
      if (search && !current(search)) return false;
      if (!navigation(ctx.request)) return;
      for (const form of searchForms(document.documentElement)) {
        let other = newest.get(form);
        if (other?.pending && other !== search) finish(other, "interrupted");
      }
      if (ctx.seq > (latest?.seq ?? 0)) latest = ctx;
      if (!boostedGet(ctx.request) || (!vt && !searchForms(targetElement(ctx)).length)) return;
      let run = ctx.fetch;
      ctx.fetch = async (url, req) => {
        let res = await run(url, req);
        while (vt && ctx === latest && !superseded(ctx) && !controlResponse(res) && searchForms(targetElement(ctx)).length) await vt;
        return res;
      };
    },
    htmx_after_request: (elt, { ctx }) => {
      if (!elt.isConnected || ctx.request.signal?.aborted) return false;
      if (navigation(ctx.request) && (ctx !== latest || superseded(ctx))) return false;
      let { search } = ctx;
      if (!search) return;
      if (!current(search)) return false;
      if (control(ctx)) return;
      let { status } = ctx.response;
      if ([401, 403, 404].includes(status)) {
        let input = typedInput(search.form);
        htmx.find(input, api.attributeValue(input, "hx-target")).replaceChildren();
      }
      return status === 200;
    },
    htmx_before_swap: (elt, { ctx, tasks }) => {
      if (ctx.search && ctx.select) ctx.search.missing = !tasks[0]?.fragment.childElementCount;
    },
    htmx_finally_request: (elt, { ctx }) => {
      let { search } = ctx;
      if (!search || !current(search)) return;
      if (control(ctx)) finish(search, "interrupted");
      else finish(search, ctx.status === "swapped" && !search.missing ? "" : "failed");
    },
    htmx_before_viewTransition: (elt, detail) => {
      let { ctx, task } = detail;
      finishTransition();
      vtCtx = ctx;
      vt = new Promise((resolve) => (vtDone = resolve));
      if (navigation(ctx.request)) detail.task = () => ctx === latest ? task() : (ctx.title = null);
    },
    htmx_after_viewTransition: (elt, { ctx }) => {
      if (ctx === vtCtx) finishTransition();
    },
    htmx_after_swap: (elt, { ctx }) => {
      if (!navigation(ctx.request)) return;
      if (ctx.seq < swappedSeq) ctx.title = null;
      else if (ctx.title !== null) swappedSeq = ctx.seq;
    },
    htmx_finally_swap: (elt, { ctx }) => {
      if (ctx === vtCtx) finishTransition();
    },
  });

  htmx.registerExtension("navigation", {
    init: (internal) => (api = internal),
    htmx_config_request: (elt, { ctx }) => {
      let { headers } = ctx.request;
      if (headers["HX-History-Restore-Request"]) {
        Object.assign(headers, api.HCON.parse(api.attributeValue(elt, "hx-config")).headers);
      }
    },
    htmx_before_swap: (elt, { ctx, tasks }) => {
      if (!navigation(ctx.request)) return;
      let tab = ctx.request.headers["HX-Boosted"] && elt?.closest?.("#mobile-bookmarks a");
      if (!tab && !matchMedia("(prefers-reduced-motion: reduce)").matches) return;
      for (const task of tasks) task.swapSpec.transition = false;
    },
    htmx_after_swap: (elt, { ctx }) => {
      if (!navigation(ctx.request)) return;
      let main = document.querySelector("main");
      if (!main || main.contains(document.activeElement)) return;
      let target = main.querySelector("h1") ?? main;
      if (!target.hasAttribute("tabindex")) target.tabIndex = -1;
      target.focus({ preventScroll: true });
    },
  });
}
