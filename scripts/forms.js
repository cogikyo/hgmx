(() => {
  const installed = Symbol.for("hgmx.forms");
  if (document[installed]) return;
  document[installed] = true;

  const lost = "The server didn't reply. Try again.";
  const flights = new WeakMap();
  const notes = new WeakMap();
  let reveal;

  const draft = form => {
    const partial = [...form.elements].filter(el => el.validity?.badInput).map(el => el.name);
    return `${new URLSearchParams(new FormData(form))} ${partial}`;
  };
  const source = ctx => (ctx?.sourceElement?.matches?.("form[data-ui-check]") ? ctx.sourceElement : null);

  document.addEventListener("htmx:config:request", e => {
    const { ctx } = e.detail;
    const form = source(ctx);
    if (!form) return;
    ctx.draft = draft(form);
    const flight = flights.get(form);
    if (flight?.draft === ctx.draft && flight.request.submitter === ctx.request.submitter) e.preventDefault();
  });

  document.addEventListener("htmx:before:request", ({ detail: { ctx } }) => {
    const form = source(ctx);
    if (!form) return;
    flights.set(form, ctx);
    notes.get(form)?.remove();
    form.ariaBusy = "true";
  });

  document.addEventListener("htmx:after:request", e => {
    const { ctx } = e.detail;
    const form = source(ctx);
    if (form && draft(form) !== ctx.draft) e.preventDefault();
  });

  document.addEventListener("htmx:before:history:update", e => {
    const { sourceElement, response } = e.detail;
    if (response?.status === 422 && sourceElement?.matches?.("form[data-ui-check]")) e.preventDefault();
  });

  document.addEventListener("htmx:before:swap", e => {
    const { ctx, tasks } = e.detail;
    const form = source(ctx);
    const main = tasks.find(task => task.type === "main");
    if (!form || !main) return;
    for (const el of main.target.querySelectorAll("[autofocus]")) el.removeAttribute("autofocus");
    const active = document.activeElement;
    const away = active && active !== document.body && !form.contains(active);
    if (ctx.scoped) {
      for (const el of main.fragment.querySelectorAll("[autofocus]")) el.removeAttribute("autofocus");
      const { scrollPaddingTop, scrollPaddingBottom } = getComputedStyle(document.documentElement);
      const top = parseFloat(scrollPaddingTop) || 0;
      const bottom = innerHeight - (parseFloat(scrollPaddingBottom) || 0);
      const box = active.getBoundingClientRect();
      if (main.target.contains(active) && box.bottom > top && box.top < bottom) reveal = main;
      return;
    }
    if (away && ctx.response.status === 422) {
      e.preventDefault();
      htmx.swap({
        sourceElement: form,
        target: main.target,
        select: ctx.select,
        text: ctx.text,
        swap: "innerMorph strip:true show:none ignoreTitle:true",
        push: "false",
        request: { headers: {} },
        scoped: true,
      });
      return;
    }
    if (main.target.contains(active)) active.blur();
    if (ctx.response.status !== 422 || !main.fragment.querySelector("[autofocus]")) return;
    main.swapSpec.show = null;
    reveal = main;
  });

  document.addEventListener("htmx:after:settle", ({ detail: { task } }) => {
    if (task !== reveal) return;
    reveal = null;
    queueMicrotask(() => {
      const el = document.activeElement;
      if (!task.target.contains(el)) return;
      const field = el.closest('[data-ui="field"], [data-ui="segments"], [data-ui="choices"]') ?? el;
      field.scrollIntoView({ block: "nearest", behavior: "instant" });
    });
  });

  document.addEventListener("htmx:error", ({ detail: { ctx } }) => {
    const form = source(ctx);
    if (!form?.isConnected || flights.get(form) !== ctx) return;
    const note = document.createElement("p");
    note.dataset.ui = "error";
    note.setAttribute("role", "alert");
    note.textContent = lost;
    notes.set(form, note);
    form.append(note);
  });

  document.addEventListener("htmx:finally:request", ({ detail: { ctx } }) => {
    const form = source(ctx);
    if (!form || flights.get(form) !== ctx) return;
    flights.delete(form);
    form.removeAttribute("aria-busy");
  });
})();
