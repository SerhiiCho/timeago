package timeago

import (
	"testing"
	"time"
)

// A Parse call that started before Reconfigure must not write a language set
// built from the old translations into the cache that Reconfigure just cleared.
func TestParseDoesNotRepopulateCacheWithStaleTranslations(t *testing.T) {
	t.Cleanup(func() { Reconfigure(Config{Language: "en"}) })

	Reconfigure(Config{
		Language:     "en",
		Translations: []LangSet{{Lang: "en", Ago: "CUSTOM"}},
	})

	// Simulates a Parse call that has copied the old config and is about to
	// load the language set.
	stale := newParser(nil)

	Reconfigure(Config{Language: "en"})

	if _, err := stale.newLangSet(); err != nil {
		t.Fatalf("newLangSet() error = %v", err)
	}

	got, err := Parse(time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if want := "1 hour ago"; got != want {
		t.Errorf("Parse() = %q, want %q", got, want)
	}
}
