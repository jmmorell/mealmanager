package domain_test

import (
	"testing"

	"github.com/jmmorell/mealmanager/internal/domain"
)

func TestNamesMatchIgnoringCaseAccentsAndSpacing(t *testing.T) {
	for name, want := range map[string]string{
		"Ceba":             "ceba",
		"  Ceba   tendra ": "ceba tendra",
		"PÈSOLS":           "pesols",
		"Plàtan":           "platan",
		"Caçó":             "caco",
		"Pinyó":            "pinyo",
		"Ñora":             "nora",
		"Col·liflor":       "col·liflor",
		"Crème fraîche":    "creme fraiche",
		"Café (NFD)":      "cafe (nfd)",
	} {
		if got := domain.NameKey(name); got != want {
			t.Errorf("NameKey(%q) = %q, want %q", name, got, want)
		}
	}
}
