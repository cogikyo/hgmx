const supported = () => typeof globalThis.PublicKeyCredential?.parseRequestOptionsFromJSON === "function";

const messages = {
  authCancelled: "That step wasn't completed. Try again.",
  authUnsupported: "This browser isn't supported here. Update it or use another one.",
  authFailed: "Something went wrong. Try again.",
};

const keys = { NotAllowedError: "authCancelled", NotSupportedError: "authUnsupported" };

class Problem extends Error {
  constructor(message, status) {
    super(message);
    this.status = status;
  }
}

async function post(url, body, signal) {
  const res = await fetch(url, {
    method: "POST",
    mode: "same-origin",
    headers: { Accept: "application/json", "Content-Type": "application/json" },
    body,
    signal,
  });
  if (res.status === 204) return {};
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw data.problem ? new Problem(data.problem, res.status) : new Error(res.statusText);
  return data;
}

async function signIn(mediation, signal) {
  const { publicKey } = await post("/auth/passkey/begin", null, signal);
  const credential = await navigator.credentials.get({
    publicKey: PublicKeyCredential.parseRequestOptionsFromJSON(publicKey),
    mediation,
    signal,
  });
  await post("/auth/passkey/finish", JSON.stringify(credential.toJSON()));
}

async function register(token) {
  const invite = token !== undefined;
  const path = invite ? "/auth/invite" : "/auth/account/passkeys";
  const { publicKey } = await post(`${path}/begin`, invite ? JSON.stringify({ token }) : undefined);
  const credential = await navigator.credentials.create({
    publicKey: PublicKeyCredential.parseCreationOptionsFromJSON(publicKey),
  });
  const data = credential.toJSON();
  await post(`${path}/finish`, JSON.stringify(invite ? { token, credential: data } : data));
}

const linkRoot = '[data-auth="link"]';
const goneProblem = '[data-auth-problem="gone"]';
let failedInvite;

function clearProblem(problem) {
  problem.dataset.authProblem = "";
  problem.textContent = "";
}

function resetInvite() {
  if (!failedInvite || !location.hash || location.hash === failedInvite.hash) return;
  const { button, problem } = failedInvite;
  failedInvite = undefined;
  button.removeAttribute("aria-disabled");
  clearProblem(problem);
}

addEventListener("hashchange", () => {
  if (!location.hash) return;
  resetInvite();
  const problem = document.querySelector(linkRoot)?.querySelector(goneProblem);
  if (problem) clearProblem(problem);
});

function show(el, err, inviteHash) {
  const problem = el.closest("[data-auth]")?.querySelector("[data-auth-problem]");
  if (!problem) return;
  problem.dataset.authProblem =
    err instanceof Problem && err.status === 410 ? "gone" : err.name === "NotSupportedError" ? "unsupported" : "";
  if (err instanceof Problem) {
    problem.textContent = err.message;
  } else {
    const key = keys[err.name] ?? "authFailed";
    problem.textContent = problem.dataset[key] || messages[key];
  }
  if (inviteHash !== undefined) {
    failedInvite = { button: el, problem, hash: inviteHash };
    if (problem.dataset.authProblem === "gone") el.ariaDisabled = "true";
    resetInvite();
  }
}

const moves = new WeakMap();

function enable(button, focused) {
  button.disabled = false;
  const now = document.activeElement;
  if (focused && (!now || now === document.body || now === button)) button.focus();
}

function settle(el) {
  const problem = el.closest("[data-auth]")?.querySelector("[data-auth-problem]");
  if (problem?.textContent) clearProblem(problem);
}

function move(button, focused, how, url) {
  location[how](url);
  settle(button);
  moves.set(button, { how, url });
  setTimeout(enable, 3000, button, focused);
}

const buttonFor = (input) => input.closest("[data-auth]")?.querySelector("[data-auth-passkey]");

let autofill;

async function scan() {
  const input = document.querySelector('input[autocomplete~="webauthn"]');
  if (autofill?.input === input) return;
  autofill?.abort();
  autofill = undefined;
  if (!input || !supported() || moves.has(buttonFor(input))) return;
  const controller = new AbortController();
  controller.input = input;
  autofill = controller;
  try {
    if (!(await PublicKeyCredential.isConditionalMediationAvailable?.()) || controller.signal.aborted) return;
    await signIn("conditional", controller.signal);
    const button = buttonFor(input);
    const url = button?.dataset.next || "/";
    location.assign(url);
    settle(input);
    if (button) moves.set(button, { how: "assign", url });
  } catch (err) {
    if (!controller.signal.aborted && err.name !== "NotAllowedError") show(input, err);
  } finally {
    if (autofill === controller) autofill = undefined;
  }
}

document.addEventListener("click", async (event) => {
  const button = event.target.closest("[data-auth-passkey]");
  if (!button || button.disabled || button.ariaDisabled === "true") return;
  if (!supported()) {
    show(button, new DOMException("", "NotSupportedError"));
    return;
  }
  autofill?.abort();
  autofill = undefined;
  const focused = document.activeElement === button;
  button.disabled = true;
  const last = moves.get(button);
  if (last) {
    move(button, focused, last.how, last.url);
    return;
  }
  const action = button.dataset.authPasskey;
  const inviteHash = action === "invite" ? location.hash : undefined;
  try {
    if (inviteHash !== undefined) {
      await register(inviteHash.slice(1));
      move(button, focused, "replace", button.dataset.next);
      return;
    }
    if (action === "register") await register();
    else await signIn();
    move(button, focused, "assign", button.dataset.next || "/");
  } catch (err) {
    if (
      action === "register" &&
      button.closest('[data-auth="passkey"]') &&
      err instanceof Problem &&
      (err.status === 401 || err.status === 403)
    ) {
      location.reload();
      return;
    }
    show(button, err, inviteHash);
    enable(button, focused);
    scan();
  }
});

// Capture runs before htmx snapshots the form values.
document.addEventListener(
  "submit",
  (event) => {
    const token = event.target.querySelector("[data-auth-link-token]");
    if (!token) return;
    if (event.target.closest(linkRoot)?.querySelector(goneProblem)) {
      event.preventDefault();
      return;
    }
    token.value = location.hash.slice(1);
  },
  true,
);

document.addEventListener("htmx:after:process", scan);
scan();
