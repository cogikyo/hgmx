{
  let api, latest, vt, vtCtx, vtDone, seq = 0, lastEdit = 0, swappedSeq = 0;
  const edits = new WeakMap();
  const asks = new WeakMap();
  const messages = {
    busy: "Searching…",
    failed: "Search failed. Press Search to retry.",
    interrupted: "Search interrupted. Press Search to retry.",
  };
  const restore = ({ headers }) => headers["HX-History-Restore-Request"];
  const navigation = (request) => request.headers["HX-Boosted"] || restore(request);
  const boostedGet = ({ headers, method }) =>
    headers["HX-Boosted"] && !restore({ headers }) && method === "GET";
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
  const inputValue = (form, name) => api.attributeValue(typedInput(form), name);
  const results = (form) => htmx.find(typedInput(form), inputValue(form, "hx-target"));
  const submitted = (search) => search?.submitter !== undefined;
  const setsUrl = (form) =>
    submitted(asks.get(form)) ||
    ["hx-replace-url", "hx-push-url"].some((name) => (inputValue(form, name) ?? "false") !== "false");
  const clashes = (ctx, form) => {
    let target = targetElement(ctx);
    if (target?.contains(form)) return true;
    if (!typedInput(form)) return false;
    return target?.contains(results(form)) || (String(ctx.push) !== "false" && setsUrl(form));
  };
  const serialize = (form) => String(new URLSearchParams(new FormData(form)));
  const current = (search) => search.pending && asks.get(search.form) === search;
  const show = (form, state = "") => {
    if ((form.dataset.state ?? "") === state) return;
    if (state) form.dataset.state = state;
    else delete form.dataset.state;
    let status = form.querySelector('[role="status"]');
    if (status) status.textContent = messages[state] ?? "";
  };
  const finish = (search, state) => {
    clearTimeout(search.timer);
    search.pending = false;
    if (state) search.seq = 0;
    show(search.form, state);
  };
  const ask = (form, data, submitter) => {
    let last = asks.get(form);
    clearTimeout(last?.timer);
    let search = { form, data, submitter, seq, pending: true, shown: last?.shown };
    asks.set(form, search);
    show(form, "busy");
    return search;
  };
  const edit = (event) => {
    let { type, target } = event;
    if (type === "change" && !target?.matches?.("select,input[type=checkbox],input[type=radio]")) return;
    let form = searchForm(target);
    if (!form) return;
    let input = typedInput(form), last = asks.get(form), data = serialize(form);
    if (type === "compositionstart") {
      if (last?.pending && !last.sent) {
        clearTimeout(last.timer);
        last.pending = false;
      }
      return;
    }
    if (last?.pending && last.data === data) return;
    edits.set(form, lastEdit = ++seq);
    if (!input || event.isComposing) return;
    if (last?.shown === data) {
      finish(last);
      last.seq = 0;
      return;
    }
    let search = ask(form, data);
    if (latest && !latest.done && restore(latest.request) && clashes(latest, form)) return finish(search, "interrupted");
    search.timer = setTimeout(() => {
      if (!input.isConnected) {
        search.shown = undefined;
        return finish(search);
      }
      htmx.trigger(input, "ui-search", { search });
      if (!search.sent) finish(search, "failed");
    }, 200);
  };
  const interrupt = (ctx, before = Infinity) => {
    for (const form of searchForms(document.documentElement)) {
      let search = asks.get(form);
      if (!search || search === ctx.search || search.seq >= before || !clashes(ctx, form)) continue;
      search.shown = undefined;
      if (search.pending) finish(search, "interrupted");
    }
  };
  const superseded = (ctx) => {
    if (lastEdit <= ctx.seq || !boostedGet(ctx.request) || control(ctx) || clientError(ctx.response?.status)) return false;
    let target = targetElement(ctx);
    for (const form of searchForms(document.documentElement)) {
      let newest = target?.contains(form) ? edits.get(form) : asks.get(form)?.seq;
      if (newest > ctx.seq && clashes(ctx, form)) return true;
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
      for (const type of ["input", "change", "compositionstart", "compositionend"]) document.addEventListener(type, edit);
      document.addEventListener("htmx:config:request", (event) => {
        let { search } = event.detail.ctx;
        queueMicrotask(() => event.defaultPrevented && search && current(search) && finish(search, "failed"));
      });
    },
    htmx_config_request: (elt, { ctx }) => {
      let form = searchForm(elt), typed = typedInput(form), event = ctx.sourceEvent;
      if (elt === form && event?.type === "submit") {
        let last = asks.get(form), data = serialize(form), { submitter } = event;
        if (last?.pending && submitted(last) && last.submitter === submitter && last.data === data) return false;
        edits.set(form, lastEdit = ++seq);
        if (typed) ctx.search = ask(form, data, submitter);
      } else if (typed && elt === typed && event?.type === "ui-search") {
        ctx.search = event.detail.search;
      }
      if (ctx.search) {
        ctx.search.sent = true;
        ctx.request.timeout = 8000;
      }
      if (navigation(ctx.request)) ctx.seq = ++seq;
      // As in a plain browser, a newer submit replaces the one still loading.
      if (elt.matches("form") && boostedGet(ctx.request) && !api.attributeValue(elt, "hx-sync")) elt.setAttribute("hx-sync", "replace");
    },
    htmx_before_request: (elt, { ctx }) => {
      if (ctx.search && !current(ctx.search)) return false;
      if (!navigation(ctx.request)) return;
      // A queued navigation starts late, so compare when the user acted.
      interrupt(ctx, ctx.seq);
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
      let { search } = ctx;
      if (search && !current(search)) return false;
      if (navigation(ctx.request) && (ctx !== latest || superseded(ctx))) {
        if (search) finish(search, "interrupted");
        return false;
      }
      if (search && !control(ctx)) {
        let { status } = ctx.response;
        if ([401, 403, 404].includes(status)) {
          results(search.form).replaceChildren();
          search.shown = undefined;
        }
        if (status !== 200 && !(status === 422 && submitted(search))) return false;
        // htmx 4.0.0 sets the URL before htmx:before:swap, so check the page here.
        let select = ctx.hx.reselect ?? ctx.select;
        if (select && !new DOMParser().parseFromString(ctx.text, "text/html").querySelector(select)) return false;
      }
      if (navigation(ctx.request)) interrupt(ctx);
    },
    htmx_response_error: (elt, { ctx }) => {
      if (!navigation(ctx.request) && ctx.request.method === "GET" && ctx.response.status >= 500) ctx.status = "kept";
    },
    htmx_finally_request: (elt, { ctx }) => {
      ctx.done = true;
      let { search } = ctx;
      if (!search || !current(search)) return;
      if (control(ctx)) return finish(search, "interrupted");
      if (ctx.status !== "swapped") return finish(search, "failed");
      if (ctx.response.status === 200) search.shown = search.data;
      finish(search);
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
