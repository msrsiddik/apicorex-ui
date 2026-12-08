// Package prefs holds the two per-person display preferences the whole suite
// shares: the interface language and the table density.
//
// They are cookies on the host, so every panel and the sign-in page see the
// same value; the cookie names and the handlers that write them live here so no
// product can drift from the others (the ledger once never saw the school
// panel's language choice because the two used different cookie names). A
// product mounts the handlers on its own /preferences/* paths — the kit's
// language and density switches post there — and reads the values back through
// Density and i18n.FromRequest.
package prefs

import (
	"net/http"
	"time"

	"github.com/msrsiddik/apicorex-ui/i18n"
)

const (
	// DensityCookie is the comfortable/compact choice.
	DensityCookie = "density"
	// LegacyDensityCookie is what Schoolyze wrote before the name was shared;
	// read as a fallback for one release, never written.
	LegacyDensityCookie = "schoolyze_density"

	Comfortable = "comfortable"
	Compact     = "compact"

	maxAge = 365 * 24 * time.Hour
)

// Density is the person's table density: Compact only when they chose it,
// Comfortable otherwise.
func Density(r *http.Request) string {
	for _, name := range []string{DensityCookie, LegacyDensityCookie} {
		if c, err := r.Cookie(name); err == nil {
			if c.Value == Compact {
				return Compact
			}
			return Comfortable
		}
	}
	return Comfortable
}

// SetLocale answers POST …/preferences/locale?value=bn|en: it remembers the
// choice and tells htmx to reload the page, so the strings, digits and dates all
// come back in the new language. secure says whether the cookie must be Secure
// for this request (a product's own proxy-aware check).
//
// It needs no sign-in, which is the point: the switch on the sign-in page works
// before anyone has a session. What it can do is set one cookie to one of the
// languages the suite serves.
func SetLocale(secure func(*http.Request) bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		value := r.URL.Query().Get("value")
		if !i18n.Valid(value) {
			http.Error(w, "unknown language", http.StatusBadRequest)
			return
		}
		setCookie(w, r, secure, i18n.LocaleCookie, value)
		w.Header().Set("HX-Refresh", "true")
		w.WriteHeader(http.StatusNoContent)
	})
}

// ToggleDensity answers POST …/preferences/density: comfortable becomes compact
// and back, then the page reloads.
func ToggleDensity(secure func(*http.Request) bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		next := Compact
		if Density(r) == Compact {
			next = Comfortable
		}
		setCookie(w, r, secure, DensityCookie, next)
		w.Header().Set("HX-Refresh", "true")
		w.WriteHeader(http.StatusNoContent)
	})
}

func setCookie(w http.ResponseWriter, r *http.Request, secure func(*http.Request) bool, name, value string) {
	http.SetCookie(w, &http.Cookie{
		Name:  name,
		Value: value,
		Path:  "/",
		// A year. These are preferences, not sessions.
		MaxAge: int(maxAge.Seconds()),
		// Readable by the page's scripts on purpose: nothing sensitive, and
		// the switch reads it back to show the current state.
		HttpOnly: false,
		Secure:   secure != nil && secure(r),
		SameSite: http.SameSiteLaxMode,
	})
}
