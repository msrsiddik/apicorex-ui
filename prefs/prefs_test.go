package prefs

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/msrsiddik/apicorex-ui/i18n"
)

func post(h http.Handler, target string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, target, nil)
	for _, c := range cookies {
		r.AddCookie(c)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func cookieNamed(w *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, c := range w.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func TestSetLocaleRemembersTheChoiceUnderTheSharedName(t *testing.T) {
	w := post(SetLocale(nil), "/preferences/locale?value=en")
	if w.Code != http.StatusNoContent || w.Header().Get("HX-Refresh") != "true" {
		t.Fatalf("code %d, HX-Refresh %q", w.Code, w.Header().Get("HX-Refresh"))
	}
	c := cookieNamed(w, i18n.LocaleCookie)
	if c == nil || c.Value != "en" || c.Path != "/" {
		t.Fatalf("cookie = %+v", c)
	}
	// And the reader every panel uses sees it.
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(c)
	if got := i18n.FromRequest(r); got != i18n.English {
		t.Errorf("FromRequest = %q, want en", got)
	}
}

func TestSetLocaleRefusesWhatItDoesNotServe(t *testing.T) {
	for _, target := range []string{"/p?value=fr", "/p?value=", "/p"} {
		if w := post(SetLocale(nil), target); w.Code != http.StatusBadRequest || len(w.Result().Cookies()) != 0 {
			t.Errorf("%s: code %d, cookies %d", target, w.Code, len(w.Result().Cookies()))
		}
	}
	r := httptest.NewRequest(http.MethodGet, "/p?value=en", nil)
	w := httptest.NewRecorder()
	SetLocale(nil).ServeHTTP(w, r)
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET: code %d, want 405", w.Code)
	}
}

// Somebody who chose English under the old cookie name keeps English until a
// release has passed.
func TestTheOldLocaleCookieIsStillRead(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(&http.Cookie{Name: i18n.LegacyLocaleCookie, Value: "en"})
	if got := i18n.FromRequest(r); got != i18n.English {
		t.Errorf("FromRequest = %q, want en from the legacy cookie", got)
	}
	r.AddCookie(&http.Cookie{Name: i18n.LocaleCookie, Value: "bn"})
	if got := i18n.FromRequest(r); got != i18n.Bangla {
		t.Errorf("FromRequest = %q, want the new cookie to win", got)
	}
}

func TestToggleDensityFlipsAndReadsTheOldName(t *testing.T) {
	w := post(ToggleDensity(nil), "/preferences/density")
	if c := cookieNamed(w, DensityCookie); c == nil || c.Value != Compact {
		t.Fatalf("first toggle = %+v, want compact", c)
	}
	w = post(ToggleDensity(nil), "/preferences/density", &http.Cookie{Name: DensityCookie, Value: Compact})
	if c := cookieNamed(w, DensityCookie); c == nil || c.Value != Comfortable {
		t.Fatalf("second toggle = %+v, want comfortable", c)
	}
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(&http.Cookie{Name: LegacyDensityCookie, Value: Compact})
	if Density(r) != Compact {
		t.Error("the legacy density cookie is not read")
	}
}
