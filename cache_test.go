package timeago

import (
	"testing"
	"time"
)

// A Parse call that started before Reconfigure must not write a language set
// built from the old translations into the cache that Reconfigure just cleared.
func TestStaleTranslations(t *testing.T) {
	t.Cleanup(func() {
		Reconfigure(Config{Language: LangEn})
	})

	Reconfigure(Config{
		Language:     LangEn,
		Translations: []LangSet{{Lang: LangEn, Ago: "CUSTOM"}},
	})

	// Simulates a Parse call that has copied the old config and is about to
	// load the language set.
	stale := newParser(nil)

	Reconfigure(Config{Language: LangEn})

	if _, err := stale.newLangSet(); err != nil {
		t.Fatalf("want no error, got %v instead", err)
	}

	got, err := Parse(time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatalf("want no error, got %v instead", err)
	}

	if want := "1 hour ago"; got != want {
		t.Errorf("want %q, got %q instead", want, got)
	}
}
