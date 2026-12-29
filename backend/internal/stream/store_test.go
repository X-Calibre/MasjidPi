package stream

import (
	"reflect"
	"testing"
)

func TestReplaceKindPreservesOtherCatalogue(t *testing.T) {
	s := &Store{}
	s.Replace([]Stream{{ID: "old-masjid"}, {ID: "old-radio", Kind: KindRadio}})
	s.ReplaceKind(KindRadio, []Stream{{ID: "new-radio", Kind: KindRadio}})
	s.ReplaceKind(KindMasjid, []Stream{{ID: "new-masjid"}})
	want := []Stream{{ID: "new-masjid"}, {ID: "new-radio", Kind: KindRadio}}
	if got := s.All(); !reflect.DeepEqual(got, want) {
		t.Fatalf("catalogue = %+v, want %+v", got, want)
	}
}
