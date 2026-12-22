{
  let api, latest, vt, vtCtx, vtDone, seq = 0, searchSeq = 0, swappedSeq = 0;
  const searches = new WeakMap();
  const submits = new WeakSet();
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
  const markSearch = (event) => {
    let { type, target } = event;
    if (type === "submit" && submits.has(event)) return;
    if (type === "change" && !target?.matches?.("select,input[type=checkbox],input[type=radio]")) return;
    let form = searchForm(target);
    if (form) searches.set(form, searchSeq = ++seq);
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
    },
    htmx_config_request: (elt, { ctx }) => {
      if (!navigation(ctx.request)) return;
      if (boostedGet(ctx.request) && ctx.sourceEvent?.type === "submit" && searchForm(elt)) {
        searches.set(elt, searchSeq = ++seq);
        submits.add(ctx.sourceEvent);
      }
      ctx.seq = ++seq;
    },
    htmx_before_request: (elt, { ctx }) => {
      if (!navigation(ctx.request)) return;
      if (ctx.seq > (latest?.seq ?? 0)) latest = ctx;
      if (!boostedGet(ctx.request) || (!vt && !searchForms(targetElement(ctx)).length)) return;
      let run = ctx.fetch;
      ctx.fetch = async (url, req) => {
        let res = await run(url, req);
        while (vt && ctx === latest && !superseded(ctx) && !controlResponse(res) && searchForms(targetElement(ctx)).length) await vt;
        return res;
      };
    },
    htmx_after_request: (elt, { ctx }) =>
      elt.isConnected &&
      !ctx.request.signal?.aborted &&
      (!navigation(ctx.request) || (ctx === latest && !superseded(ctx))),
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
