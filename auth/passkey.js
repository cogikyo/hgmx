const supported = () => typeof globalThis.PublicKeyCredential?.parseRequestOptionsFromJSON === "function";

const messages = {
  authCancelled: "That step wasn't completed. Try again.",
  authUnsupported: "This browser isn't supported here. Update it or use another one.",
  authFailed: "Something went wrong. Try again.",
};

const keys = { NotAllowedError: "authCancelled", NotSupportedError: "authUnsupported" };

class Problem extends Error {}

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
  if (!res.ok) throw data.problem ? new Problem(data.problem) : new Error(res.statusText);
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

function show(el, err) {
  const problem = el.closest("[data-auth]")?.querySelector("[data-auth-problem]");
  if (!problem) return;
  if (err instanceof Problem) {
    problem.textContent = err.message;
    return;
  }
  const key = keys[err.name] ?? "authFailed";
  problem.textContent = problem.dataset[key] || messages[key];
}

let autofill;

async function scan() {
  const input = document.querySelector('input[autocomplete~="webauthn"]');
  if (autofill?.input === input) return;
  autofill?.abort();
  autofill = undefined;
  if (!input || !supported()) return;
  const controller = new AbortController();
  controller.input = input;
  autofill = controller;
  try {
    if (!(await PublicKeyCredential.isConditionalMediationAvailable?.()) || controller.signal.aborted) return;
    await signIn("conditional", controller.signal);
    const button = input.closest("[data-auth]")?.querySelector("[data-auth-passkey]");
    location.assign(button?.dataset.next || "/");
  } catch (err) {
    if (!controller.signal.aborted && err.name !== "NotAllowedError") show(input, err);
  } finally {
    if (autofill === controller) autofill = undefined;
  }
}

document.addEventListener("click", async (event) => {
  const button = event.target.closest("[data-auth-passkey]");
  if (!button || button.disabled) return;
  if (!supported()) {
    show(button, new DOMException("", "NotSupportedError"));
    return;
  }
  autofill?.abort();
  autofill = undefined;
  button.disabled = true;
  try {
    if (button.dataset.authPasskey === "invite") {
      await register(location.hash.slice(1));
      location.replace(button.dataset.next);
      return;
    }
    if (button.dataset.authPasskey === "register") await register();
    else await signIn();
    location.assign(button.dataset.next || "/");
  } catch (err) {
    show(button, err);
    button.disabled = false;
    scan();
  }
});

// Capture runs before htmx snapshots the form values.
document.addEventListener(
  "submit",
  (event) => {
    const token = event.target.querySelector("[data-auth-link-token]");
    if (token) token.value = location.hash.slice(1);
  },
  true,
);

document.addEventListener("htmx:after:process", scan);
scan();
