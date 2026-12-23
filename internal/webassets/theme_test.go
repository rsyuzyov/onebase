package webassets

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestThemeHandlerServesTokensAndSwitcher(t *testing.T) {
	h := http.StripPrefix("/vendor/theme/", ThemeHandler())
	cases := map[string]string{
		"theme.css": `html[data-ob-theme="taxi"][data-ob-dark="1"]`,
		"theme.js":  `data-ob-theme-switcher`,
	}
	for name, want := range cases {
		req := httptest.NewRequest("GET", "/vendor/theme/"+name, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Fatalf("%s: status = %d, want 200", name, rec.Code)
		}
		if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "no-cache") {
			t.Errorf("%s: Cache-Control = %q, want no-cache", name, cc)
		}
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("%s: body does not contain %q", name, want)
		}
	}
	// The switcher script must carry all four theme keys.
	req := httptest.NewRequest("GET", "/vendor/theme/theme.js", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	for _, key := range []string{"v85-light", "v85-dark", "taxi-light", "taxi-dark"} {
		if !strings.Contains(rec.Body.String(), key) {
			t.Errorf("theme.js: missing theme key %q", key)
		}
	}
}
