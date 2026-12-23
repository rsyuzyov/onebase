package launcher

import (
	"strings"
	"testing"
)

func TestLauncherPagesIncludeSharedThemeAssets(t *testing.T) {
	index := renderIndex(t, nil, nil)
	for _, want := range []string{
		`/vendor/theme/theme.css`,
		`/vendor/theme/theme.js`,
		`data-ob-theme-switcher`,
	} {
		if !strings.Contains(index, want) {
			t.Errorf("page-index does not include %q", want)
		}
	}
	for name, src := range map[string]string{
		"configurator": cfgHead,
		"forms":        tplFormsBase,
	} {
		for _, want := range []string{`/vendor/theme/theme.css`, `/vendor/theme/theme.js`} {
			if !strings.Contains(src, want) {
				t.Errorf("%s template does not include %q", name, want)
			}
		}
	}
	for name, src := range map[string]string{
		"configurator": cfgHead,
		"forms":        tplFormsBase,
	} {
		if !strings.Contains(src, `data-ob-theme-switcher`) {
			t.Errorf("%s template does not include the theme switcher", name)
		}
	}
}
