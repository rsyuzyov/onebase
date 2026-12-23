package ui

import (
	"strings"
	"testing"
)

func TestTemplatesIncludeSharedThemeAssetsAndSwitcher(t *testing.T) {
	src := templateSource()
	for _, want := range []string{
		`/vendor/theme/theme.css`,
		`/vendor/theme/theme.js`,
		`/static/ob-theme.css`,
		`data-ob-theme-switcher`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("template source does not include %q", want)
		}
	}
	if len(obThemeCSS) == 0 || !strings.Contains(string(obThemeCSS), `html[data-ob-theme]`) {
		t.Error("embedded ob-theme.css is missing or not scoped to data-ob-theme")
	}
}
