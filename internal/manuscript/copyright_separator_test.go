// ABOUTME: Distinguishes an omitted copyright separator from explicit suppression.
// ABOUTME: Checks the resolved value and the absence of separator spacing.
package manuscript

import "testing"

func TestRT101CopyrightSeparator(t *testing.T) {
	for _, want := range []string{"———", "", "•"} {
		c := map[string]any{"credits": []any{"Credit"}}
		if want != "———" {
			c["separator"] = want
		}
		cfg, err := loadConfigWithSource(t.TempDir(), Options{}, map[string]any{"folio": map[string]any{"manuscript": map[string]any{"copyright": c}}})
		if err != nil {
			t.Fatal(err)
		}
		legal := cfg.Folio.Manuscript.Copyright
		if legal.Separator != want {
			t.Errorf("separator %q, want %q", legal.Separator, want)
		}
		legal.Body = nil
		top, _ := composeCopyrightBlocks(Metadata{}, cfg, legal)
		if want == "" && len(top) != 1 {
			t.Errorf("unexpected separator block: %q", top)
		}
	}
}
