// Sign in with a passkey, on the suite's sign-in page.
//
// The server makes the challenge (POST <start>, the page's CSRF token in the
// form body) and checks the answer: this script only lets the browser sign
// it and posts the answer as an ordinary form, so whatever comes next — the
// institution chooser, an address check, the redirect — is the server's page.
//
// Two ways in: the button, and the browser's own list under the email field
// (conditional UI, where the browser offers it). A browser without passkeys
// never shows the button.
(function () {
  "use strict";
  const root = document.querySelector("[data-passkey-login]");
  if (!root) return;
  const PKC = window.PublicKeyCredential;
  if (!PKC || !navigator.credentials || !window.fetch) return;

  const button = root.querySelector("[data-passkey-button]");
  const form = root.querySelector("[data-passkey-form]");
  const errorBox = root.querySelector("[data-passkey-error]");

  const fromB64url = (s) => {
    const b = atob(s.replace(/-/g, "+").replace(/_/g, "/") + "===".slice((s.length + 3) % 4));
    const out = new Uint8Array(b.length);
    for (let i = 0; i < b.length; i++) out[i] = b.charCodeAt(i);
    return out.buffer;
  };
  const toB64url = (buf) => {
    const b = new Uint8Array(buf);
    let s = "";
    for (let i = 0; i < b.length; i++) s += String.fromCharCode(b[i]);
    return btoa(s).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
  };

  // The server's options are JSON (base64url for the bytes); browsers that
  // can read them directly do, the rest are converted here.
  const requestOptions = (o) => {
    if (typeof PKC.parseRequestOptionsFromJSON === "function") return PKC.parseRequestOptionsFromJSON(o);
    const out = Object.assign({}, o, { challenge: fromB64url(o.challenge) });
    if (o.allowCredentials)
      out.allowCredentials = o.allowCredentials.map((c) => Object.assign({}, c, { id: fromB64url(c.id) }));
    return out;
  };
  const answerJSON = (cred) => {
    if (typeof cred.toJSON === "function") return cred.toJSON();
    const r = cred.response;
    return {
      id: cred.id,
      rawId: toB64url(cred.rawId),
      type: cred.type,
      authenticatorAttachment: cred.authenticatorAttachment || undefined,
      clientExtensionResults: cred.getClientExtensionResults ? cred.getClientExtensionResults() : {},
      response: {
        clientDataJSON: toB64url(r.clientDataJSON),
        authenticatorData: toB64url(r.authenticatorData),
        signature: toB64url(r.signature),
        userHandle: r.userHandle ? toB64url(r.userHandle) : undefined,
      },
    };
  };

  const fail = () => {
    errorBox.textContent = root.dataset.msgFailed || "";
    errorBox.classList.remove("hidden");
    button.disabled = false;
  };

  const start = async () => {
    const res = await fetch(root.dataset.start, {
      method: "POST",
      credentials: "same-origin",
      cache: "no-store",
      headers: { "Content-Type": "application/x-www-form-urlencoded" },
      body: "_csrf=" + encodeURIComponent(root.dataset.csrf || ""),
    });
    if (!res.ok) throw new Error("start " + res.status);
    return res.json();
  };

  const finish = (ceremony, cred) => {
    form.elements.ceremony.value = ceremony;
    form.elements.credential.value = JSON.stringify(answerJSON(cred));
    form.submit();
  };

  let pending = null; // the conditional request, cancelled when the button is used

  const signIn = async () => {
    if (pending) pending.abort();
    button.disabled = true;
    errorBox.classList.add("hidden");
    try {
      const ch = await start();
      const cred = await navigator.credentials.get({ publicKey: requestOptions(ch.options.publicKey) });
      if (!cred) return fail();
      finish(ch.ceremony, cred);
    } catch (e) {
      if (e && e.name === "AbortError") {
        button.disabled = false;
        return;
      }
      fail();
    }
  };

  root.hidden = false;
  button.addEventListener("click", signIn);

  // The browser's list under the email field, asked for when the field is
  // first touched — not on every page load: each challenge counts against the
  // address's limit, and an office shares one address. Quiet when it fails:
  // the button and the password are still there.
  const email = document.querySelector('input[autocomplete~="webauthn"]');
  if (email && typeof PKC.isConditionalMediationAvailable === "function") {
    const listen = () => PKC.isConditionalMediationAvailable().then(async (ok) => {
      if (!ok) return;
      try {
        const ch = await start();
        pending = new AbortController();
        const cred = await navigator.credentials.get({
          publicKey: requestOptions(ch.options.publicKey),
          mediation: "conditional",
          signal: pending.signal,
        });
        if (cred) finish(ch.ceremony, cred);
      } catch (_) {
        /* the person can still press the button */
      }
    });
    // A tap or a key, not focus: the field is focused on load.
    let asked = false;
    const once = () => {
      if (asked) return;
      asked = true;
      listen();
    };
    email.addEventListener("pointerdown", once);
    email.addEventListener("keydown", once);
  }
})();
