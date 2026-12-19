package snapshot

import "testing"

func TestStoreDetectsUnchangedContent(t *testing.T) {
	store := New(t.TempDir())
	first, err := store.Save("device-1", "config", []byte("version 1\n"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.Save("device-1", "config", []byte("version 1\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !first.Changed || second.Changed || first.Hash != second.Hash {
		t.Fatalf("unexpected versions: %#v %#v", first, second)
	}
}

func TestParsedSaveChangedAndRemove(t *testing.T) {
	store := New(t.TempDir())
	changed, err := store.SaveParsed("dev-1", "ports", []byte("{\"status\":\"success\"}\n"))
	if err != nil || !changed {
		t.Fatalf("changed=%v err=%v", changed, err)
	}
	changed, err = store.SaveParsed("dev-1", "ports", []byte("{\"status\":\"success\"}\n"))
	if err != nil || changed {
		t.Fatalf("second changed=%v err=%v", changed, err)
	}
	removed, err := store.RemoveParsed("dev-1", "ports")
	if err != nil || !removed {
		t.Fatalf("removed=%v err=%v", removed, err)
	}
	removed, err = store.RemoveParsed("dev-1", "ports")
	if err != nil || removed {
		t.Fatalf("second removed=%v err=%v", removed, err)
	}
}

func TestStoreRejectsTraversal(t *testing.T) {
	store := New(t.TempDir())
	if _, err := store.Save("device-1", "../../escape", []byte("bad")); err == nil {
		t.Fatal("expected unsafe name error")
	}
}
