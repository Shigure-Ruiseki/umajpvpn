package app

import (
	"path/filepath"
	"testing"
)

func TestPreferencesDefaultMinimizeOnClose(t *testing.T) {
	store, err := newPreferencesStore(filepath.Join(t.TempDir(), "preferences.json"))
	if err != nil {
		t.Fatalf("newPreferencesStore() error = %v", err)
	}
	if got := store.get().MinimizeOnClose; !got {
		t.Fatal("MinimizeOnClose default = false, want true")
	}
}

func TestPreferencesPersistMinimizeOnClose(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preferences.json")
	store, err := newPreferencesStore(path)
	if err != nil {
		t.Fatalf("newPreferencesStore() error = %v", err)
	}
	if err := store.set(Preferences{MinimizeOnClose: false}); err != nil {
		t.Fatalf("set() error = %v", err)
	}

	reloaded, err := newPreferencesStore(path)
	if err != nil {
		t.Fatalf("reload preferences error = %v", err)
	}
	if got := reloaded.get().MinimizeOnClose; got {
		t.Fatal("persisted MinimizeOnClose = true, want false")
	}
}
