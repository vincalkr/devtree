package i18n

import "testing"

func TestCatalogParity(t *testing.T) {
	ref := catalog["it"]
	for code, table := range catalog {
		if len(table) != len(ref) {
			t.Errorf("language %s has %d keys, want %d", code, len(table), len(ref))
		}
		for key := range ref {
			if _, ok := table[key]; !ok {
				t.Errorf("language %s missing key %q", code, key)
			}
		}
	}
	for _, lang := range Supported {
		if _, ok := catalog[lang.Code]; !ok {
			t.Errorf("supported language %s has no catalog", lang.Code)
		}
	}
}

func TestTranslationAndFormatting(t *testing.T) {
	Set("en")
	if got := T("ui.refresh"); got != "Refresh" {
		t.Errorf("got %q", got)
	}
	if got := T("usb.bus_port", 2, 2); got != "Bus 002 · port 002" {
		t.Errorf("got %q", got)
	}
	Set("xx")
	if got := T("ui.refresh"); got != "Aggiorna" {
		t.Errorf("fallback got %q", got)
	}
}
