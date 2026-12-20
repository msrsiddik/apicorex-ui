package components

import (
	"bytes"
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/msrsiddik/apicorex-ui/i18n"
)

var scriptTag = regexp.MustCompile(`<script[^>]*>`)

func renderWithNonce(t *testing.T, c templ.Component, nonce string) string {
	t.Helper()
	ctx := templ.WithNonce(i18n.WithLocale(context.Background(), i18n.English), nonce)
	var buf bytes.Buffer
	if err := c.Render(ctx, &buf); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

// Under a nonce-based Content-Security-Policy a <script> without the page's
// nonce does not run. Every one the kit writes carries it, from the context
// (templ.WithNonce, set by the consumer from Core's X-ApiCoreX-CSP-Nonce).
func TestEveryScriptCarriesTheNonce(t *testing.T) {
	page := Page{BasePath: "/school", Locale: i18n.English, Density: "comfortable", Active: "x",
		Nav: []NavItem{{Key: "x", Label: "X", Icon: "x", Href: "/school/"}}}
	for name, c := range map[string]templ.Component{
		"Shell":         Shell(page, Icon("x", "")),
		"Login":         Login(LoginPage{BasePath: "/login", Locale: i18n.English}),
		"PageBehaviour": PageBehaviour(),
	} {
		html := renderWithNonce(t, c, "N0nce")
		tags := scriptTag.FindAllString(html, -1)
		if len(tags) == 0 {
			t.Errorf("%s rendered no <script> — the test is not looking at the right thing", name)
		}
		for _, tag := range tags {
			if !strings.Contains(tag, `nonce="N0nce"`) {
				t.Errorf("%s: %s has no nonce", name, tag)
			}
		}
	}
}

// Inline event handlers never run under the CSP, nonce or not.
func TestConfirmSubmitHasNoInlineHandlers(t *testing.T) {
	html := renderWithNonce(t, ConfirmSubmit(ConfirmProps{FormID: "f", TriggerLabel: "Delete", Title: "Sure?", ConfirmLabel: "Yes"}), "n")
	if regexp.MustCompile(`\son[a-z]+=`).MatchString(html) {
		t.Fatalf("inline handler in %s", html)
	}
	if !strings.Contains(html, "data-dialog-open-next") || !strings.Contains(html, "data-dialog-close") {
		t.Fatalf("the dialog buttons lost their hooks: %s", html)
	}
	pb := renderWithNonce(t, PageBehaviour(), "n")
	for _, hook := range []string{"data-dialog-open-next", "data-dialog-open]", "data-dialog-close", "data-print", "data-autosubmit", "data-prompt-field"} {
		if !strings.Contains(pb, hook) {
			t.Errorf("pageBehaviour does not handle %s", hook)
		}
	}
}
