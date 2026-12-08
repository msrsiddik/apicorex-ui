package components

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/msrsiddik/apicorex-ui/i18n"
)

func renderShell(t *testing.T, active string) string {
	t.Helper()
	ctx := i18n.WithLocale(context.Background(), i18n.English)
	var buf bytes.Buffer
	p := Page{
		BasePath: "/school", Locale: i18n.English, Density: "comfortable",
		Active: active,
		Nav: []NavItem{
			{Key: "dashboard", Label: "Dashboard", Icon: "layout-dashboard", Href: "/school/"},
			{Key: "students", Label: "Students", Icon: "graduation-cap", Href: "/school/students"},
		},
	}
	if err := Shell(p, Icon("x", "")).Render(ctx, &buf); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

// Language and density are set-once preferences: they live in the user menu,
// once, and not in the header on every page.
func TestShellKeepsTheTogglesInTheUserMenuOnly(t *testing.T) {
	html := renderShell(t, "dashboard")
	if n := strings.Count(html, `preferences/locale?value=bn`); n != 1 {
		t.Fatalf("language switch rendered %d times, want exactly 1 (in the user menu)", n)
	}
	if n := strings.Count(html, `preferences/density`); n != 1 {
		t.Fatalf("density switch rendered %d times, want exactly 1", n)
	}
	menu := strings.Index(html, `dropdown-content`)
	if menu < 0 || strings.Index(html, `preferences/locale`) < menu {
		t.Fatal("the language switch is not inside the user menu")
	}
}

// The active entry is a soft tint with a start-edge bar, not a solid block, and
// only the active one carries them.
func TestShellMarksTheActiveEntrySoftly(t *testing.T) {
	html := renderShell(t, "students")
	if strings.Contains(html, "bg-primary text-primary-content") {
		t.Error("the active nav entry is still a solid primary block")
	}
	if n := strings.Count(html, `aria-current="page"`); n != 1 {
		t.Errorf("aria-current on %d entries, want 1", n)
	}
	if n := strings.Count(html, `start-0 w-[3px]`); n != 1 {
		t.Errorf("start-edge indicator rendered %d times, want 1", n)
	}
}

func renderTwoProducts(t *testing.T, active string) string {
	t.Helper()
	ctx := i18n.WithLocale(context.Background(), i18n.English)
	var buf bytes.Buffer
	p := Page{
		BasePath: "/school", Locale: i18n.English, Active: active,
		Nav: []NavItem{
			{Key: "dashboard", Label: "Dashboard", Icon: "layout-dashboard", Href: "/school/", Group: "schoolyze", GroupLabel: "School"},
			{Key: "accounting/journal", Label: "Journal", Icon: "notebook", Href: "/accounting/journal", Group: "accounting", GroupLabel: "Accounting"},
		},
	}
	if err := Shell(p, Icon("x", "")).Render(ctx, &buf); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

// A merged menu's groups fold away, each remembered under its own name, and the
// group that holds the open page says so (so it is never folded out of sight).
func TestMergedMenuGroupsAreCollapsibleAndRemembered(t *testing.T) {
	html := renderTwoProducts(t, "accounting/journal")
	if n := strings.Count(html, `aria-controls="nav-group-`); n != 2 {
		t.Fatalf("%d group buttons, want 2", n)
	}
	if !strings.Contains(html, `key: &#34;accounting&#34;, has: true`) {
		t.Error("the accounting group should know it holds the active page")
	}
	if !strings.Contains(html, `key: &#34;schoolyze&#34;, has: false`) {
		t.Error("the school group should know it does not")
	}
	if !strings.Contains(html, "navGroups") {
		t.Error("folded state is not remembered")
	}
}

// One product alone has no headings, so nothing to fold.
func TestASingleProductMenuHasNoGroupButtons(t *testing.T) {
	if html := renderShell(t, "dashboard"); strings.Contains(html, `aria-controls="nav-group-`) {
		t.Error("a single unlabelled section should not render a group button")
	}
}
