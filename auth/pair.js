const states = ["waiting", "approved", "expired", "throttled"];

let watching;
let opener;
let busy = false;

function show(dialog, state) {
  dialog.dataset.authPairState = state;
  for (const section of dialog.querySelectorAll("[data-auth-pair-when]")) {
    section.hidden = section.dataset.authPairWhen !== state;
  }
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
  dialog.addEventListener("close", () => controller.abort(), { once: true });
  const tick = async () => {
    if (controller.signal.aborted || !dialog.isConnected) return;
    const state = await status(controller.signal);
    if (controller.signal.aborted || !dialog.isConnected) return;
    if (state === "waiting") {
      setTimeout(tick, 2000);
      return;
    }
    controller.abort();
    show(dialog, states.includes(state) ? state : "expired");
    if (state === "approved") dialog.querySelector("[data-auth-pair-finish]")?.submit();
  };
  setTimeout(tick, 2000);
}

async function open(spot) {
  watching?.abort();
  const from = spot.closest("[data-auth-pair-dialog]");
  if (!from) opener = spot;
  const res = await fetch("/auth/pair", {
    method: "POST",
    headers: { Accept: "text/html" },
    body: new URLSearchParams({ next: spot.dataset.next ?? "" }),
  });
  const dialog = new DOMParser()
    .parseFromString(await res.text(), "text/html")
    .querySelector("[data-auth-pair-dialog]");
  if (!dialog) throw new Error(res.statusText);
  if (from && !from.open) return;
  document.adoptNode(dialog);
  const old = document.querySelector("[data-auth-pair-dialog]");
  if (old) old.replaceWith(dialog);
  else (spot.closest("[data-auth]") ?? document.body).append(dialog);
  if (from) opener?.focus();
  dialog.showModal();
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
