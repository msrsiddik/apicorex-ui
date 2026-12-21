package assets

import (
	"os/exec"
	"strings"
	"testing"
)

// js/passkey-login.js under Node with a stand-in for the page and the
// browser: it stays hidden without passkeys, does not ask for a challenge on
// load, and turns the browser's answer (ArrayBuffers) into the JSON the server
// reads, posted as the form. Skipped where Node is not installed.
const passkeyDriver = `
const fs = require("fs");
const src = fs.readFileSync(process.argv[1], "utf8");
const b64 = (s) => Buffer.from(s).toString("base64url");
const buf = (s) => new Uint8Array(Buffer.from(s)).buffer;

function page(withPasskeys) {
  const log = { fetches: [], gets: [], submitted: null };
  const listeners = {};
  const el = (extra) => Object.assign({ classList: { add() {}, remove() {} }, addEventListener(t, f) { listeners[t] = f; } }, extra);
  const form = el({ elements: { ceremony: { value: "" }, credential: { value: "" } }, submit() { log.submitted = { ceremony: this.elements.ceremony.value, credential: this.elements.credential.value }; } });
  const button = el({ disabled: false });
  const root = el({ hidden: true, dataset: { start: "/login/passkey/start", csrf: "tok", msgFailed: "failed" },
    querySelector(q) { return q === "[data-passkey-button]" ? button : q === "[data-passkey-form]" ? form : el({ textContent: "" }); } });
  const email = el({});
  const g = {
    atob: (s) => Buffer.from(s, "base64").toString("binary"),
    btoa: (s) => Buffer.from(s, "binary").toString("base64"),
    document: { querySelector(q) { return q === "[data-passkey-login]" ? root : q.includes("webauthn") ? email : null; } },
    fetch: async (url, init) => { log.fetches.push({ url, body: init.body }); return { ok: true, json: async () => ({ ceremony: "cer_1", options: { publicKey: { challenge: b64("chal"), rpId: "localhost", allowCredentials: [{ type: "public-key", id: b64("cid") }] } } }) }; },
    navigator: { credentials: { get: async (o) => { log.gets.push(o); return {
      id: b64("cid"), rawId: buf("cid"), type: "public-key", authenticatorAttachment: "platform",
      getClientExtensionResults: () => ({}),
      response: { clientDataJSON: buf("cd"), authenticatorData: buf("ad"), signature: buf("sig"), userHandle: buf("uh") } }; } } },
  };
  if (withPasskeys) g.PublicKeyCredential = { isConditionalMediationAvailable: async () => true };
  g.window = g;
  new Function("window", "document", "navigator", "fetch", "atob", "btoa", src)(g, g.document, g.navigator, g.fetch, g.atob, g.btoa);
  return { g, root, button, email, listeners, log };
}

(async () => {
  const none = page(false);
  const p = page(true);
  const loadFetches = p.log.fetches.length;
  await p.listeners.click();
  const sent = JSON.parse(p.log.submitted.credential);
  const opts = p.log.gets[0].publicKey;
  process.stdout.write(JSON.stringify({
    hiddenWithout: none.root.hidden, shownWith: !p.root.hidden, loadFetches,
    startBody: p.log.fetches[0].body, startURL: p.log.fetches[0].url,
    challenge: Buffer.from(opts.challenge).toString(), allowID: Buffer.from(opts.allowCredentials[0].id).toString(),
    ceremony: p.log.submitted.ceremony, sent,
  }));
})().catch((e) => { console.error(e); process.exit(1); });
`

func TestPasskeyLoginScript(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	out, err := exec.Command(node, "-e", passkeyDriver, "js/passkey-login.js").CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	got := string(out)
	for _, want := range []string{
		`"hiddenWithout":true`, `"shownWith":true`,
		`"loadFetches":0`, // no challenge until the person acts
		`"startBody":"_csrf=tok"`, `"startURL":"/login/passkey/start"`,
		`"challenge":"chal"`, `"allowID":"cid"`, `"ceremony":"cer_1"`,
		`"rawId":"Y2lk"`, `"clientDataJSON":"Y2Q"`, `"authenticatorData":"YWQ"`, `"signature":"c2ln"`, `"userHandle":"dWg"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
}
