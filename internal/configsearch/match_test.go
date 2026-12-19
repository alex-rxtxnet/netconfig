package configsearch

import (
	"reflect"
	"testing"
	"time"
)

func TestFindMatches(t *testing.T) {
	content := "!\r\ninterface Vlan1\r\n ip address 10.0.0.1\r\n"
	want := []Match{{Line: 2, Before: "!", Text: "interface Vlan1", After: " ip address 10.0.0.1", Ranges: [][2]int{{0, 9}}}}
	if got := FindMatches(content, "Interface"); !reflect.DeepEqual(got, want) {
		t.Fatalf("matches = %#v, want %#v", got, want)
	}
}

func TestFindMatchesUnicodeAndMultiple(t *testing.T) {
	got := FindMatches("СетЬ сеть\nlast", "сЕТь")
	if len(got) != 1 || got[0].Line != 1 || got[0].After != "last" {
		t.Fatalf("unexpected matches: %#v", got)
	}
	wantRanges := [][2]int{{0, 8}, {9, 17}}
	if !reflect.DeepEqual(got[0].Ranges, wantRanges) {
		t.Fatalf("ranges = %#v, want %#v", got[0].Ranges, wantRanges)
	}
	if FindMatches("anything", "missing") != nil || FindMatches("anything", " ") != nil {
		t.Fatal("empty or missing query must return no matches")
	}
}

func TestCursorRoundTripAndFingerprint(t *testing.T) {
	from := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	req := Request{Query: "interface", Scope: History, Device: "sw-1", From: &from}
	encoded, err := EncodeCursor(req, 25)
	if err != nil {
		t.Fatal(err)
	}
	offset, err := DecodeCursor(req, encoded)
	if err != nil || offset != 25 {
		t.Fatalf("offset = %d, err = %v", offset, err)
	}
	changed := req
	changed.Query = "other"
	if _, err := DecodeCursor(changed, encoded); err == nil {
		t.Fatal("changed fingerprint accepted")
	}
	if _, err := DecodeCursor(req, "not-base64"); err == nil {
		t.Fatal("bad cursor accepted")
	}
}
