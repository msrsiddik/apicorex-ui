package components

import (
	"strings"
	"testing"
)

// A field named "method" (a payment form's payment method) hides the form's
// own .method, and one named "target" its .target. Read that way the guard
// threw on such a form, or passed it by, and a second click sent it again.
func TestSubmitGuardReadsTheFormsAttributes(t *testing.T) {
	page := renderWithNonce(t, PageBehaviour(), "n")
	if !strings.Contains(page, "f.getAttribute('method')") || !strings.Contains(page, "f.getAttribute('target')") {
		t.Error("the double-submit guard does not read the form's method and target attributes")
	}
	for _, shadowed := range []string{"(f.method", "f.target "} {
		if strings.Contains(page, shadowed) {
			t.Errorf("the guard reads %q, which a field of that name hides", shadowed)
		}
	}
}
