const states = ["waiting", "approved", "expired", "throttled"];

let watching;
let busy = false;

function announce(dialog) {
  const code = dialog.querySelector("[data-auth-pair-code]")?.textContent ?? "";
  const detail = { state: dialog.dataset.authPairState, code };
  dialog.dispatchEvent(new CustomEvent("auth-pair", { bubbles: true, detail }));
}

function show(dialog, state) {
  dialog.dataset.authPairState = state;
  for (const section of dialog.querySelectorAll("[data-auth-pair-when]")) {
    section.hidden = section.dataset.authPairWhen !== state;
  }
  announce(dialog);
}

async function status(signal) {
  let res;
  try {
    res = await fetch("/auth/pair", { headers: { Accept: "application/json" }, signal });
  } catch {
    return "waiting";
  }
  if (res.status === 429 || res.status >= 500) return "waiting";
  if (!res.ok) return "expired";
  try {
    return (await res.json()).state;
  } catch {
    return "expired";
  }
}

function watch(dialog) {
  const controller = new AbortController();
  watching = controller;
  dialog.addEventListener("close", () => controller.abort(), { once: true, signal: controller.signal });
  const stopped = () => controller.signal.aborted || !dialog.isConnected || !dialog.open;
  const tick = async () => {
    if (stopped()) return;
    const state = await status(controller.signal);
    if (stopped()) return;
    if (state === "waiting") {
      setTimeout(tick, 2000);
      return;
    }
    controller.abort();
    show(dialog, states.includes(state) ? state : "expired");
    if (state === "approved" && dialog.open) dialog.querySelector("[data-auth-pair-finish]")?.submit();
  };
  setTimeout(tick, 2000);
}

// Refills in place so the aria-live region announces the new code.
function refill(dialog, fresh) {
  const live = dialog.querySelector("[aria-live]");
  const focused = live.contains(document.activeElement);
  live.replaceChildren(...fresh.querySelector("[aria-live]").childNodes);
  dialog.dataset.authPairState = fresh.dataset.authPairState;
  if (focused) dialog.querySelector("form[method=dialog] button")?.focus();
}

function place(spot, dialog) {
  document.adoptNode(dialog);
  const old = document.querySelector("[data-auth-pair-dialog]");
  if (old) old.replaceWith(dialog);
  else (spot.closest("[data-auth]") ?? document.body).append(dialog);
  if (!spot.hasAttribute("data-auth-pair-inline")) {
    dialog.showModal();
    return;
  }
  const focused = document.activeElement;
  dialog.show();
  if (!dialog.contains(document.activeElement)) focused?.focus({ preventScroll: true });
}

async function open(spot) {
  const from = spot.closest("[data-auth-pair-dialog]");
  if (!from && document.querySelector("[data-auth-pair-dialog]")?.open) return;
  watching?.abort();
  const res = await fetch("/auth/pair", {
    method: "POST",
    headers: { Accept: "text/html" },
    body: new URLSearchParams({ next: spot.dataset.next ?? "" }),
  });
  const fresh = new DOMParser()
    .parseFromString(await res.text(), "text/html")
    .querySelector("[data-auth-pair-dialog]");
  if (!fresh) throw new Error(res.statusText);
  if (from && !from.open) return;
  const dialog = from ?? fresh;
  if (from) refill(from, fresh);
  else place(spot, fresh);
  announce(dialog);
  if (dialog.dataset.authPairState === "waiting") watch(dialog);
}

function fail(spot) {
  spot.closest("dialog")?.close();
  const problem = spot.closest("[data-auth]")?.querySelector("[data-auth-problem]");
  if (problem) problem.textContent = problem.dataset.authFailed || "Something went wrong. Try again.";
}

document.addEventListener("click", async (event) => {
  const spot = event.target.closest("[data-auth-pair]");
  if (!spot || busy) return;
  event.preventDefault();
  busy = true;
  try {
    await open(spot);
  } catch {
    fail(spot);
  } finally {
    busy = false;
  }
});
