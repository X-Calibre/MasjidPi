package radio

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"

	"github.com/X-Calibre/MasjidFrame/backend/internal/stream"
)

func TestRemoteCatalogueRetainsLastKnownGood(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "radio.json")
	verify := func(_ context.Context, _, sig []byte) error {
		if string(sig) != "valid" {
			return errors.New("bad signature")
		}
		return nil
	}
	r := NewRemoteCatalogue(path)
	r.verify = verify
	doc := Document{SchemaVersion: 1, Revision: 1, Stations: Catalogue()}
	doc.Stations[0].FallbackURLs = []string{"https://example.com/independent"}
	encode := func(doc Document, signature string) signedCatalogue {
		payload, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		return signedCatalogue{Payload: payload, Signature: []byte(signature)}
	}
	if changed, err := r.accept(ctx, encode(doc, "valid")); !changed || err != nil {
		t.Fatalf("valid catalogue: changed=%v err=%v", changed, err)
	}
	doc.Revision = 2
	doc.Stations[0].URL = "file:///etc/passwd"
	if _, err := r.accept(ctx, encode(doc, "valid")); err == nil {
		t.Fatal("unsafe endpoint accepted")
	}
	doc.Stations[0].URL = "https://example.com/new"
	if _, err := r.accept(ctx, encode(doc, "invalid")); err == nil {
		t.Fatal("bad signature accepted")
	}
	doc.Revision = 1
	if _, err := r.accept(ctx, encode(doc, "valid")); err == nil {
		t.Fatal("revision conflict accepted")
	}
	reloaded := NewRemoteCatalogue(path)
	reloaded.verify = verify
	if err := reloaded.Load(ctx); err != nil {
		t.Fatal(err)
	}
	if reloaded.current.Revision != 1 || len(reloaded.Stations()[0].FallbackURLs) != 1 ||
		reloaded.Stations()[0].URL != Catalogue()[0].URL ||
		reloaded.Stations()[0].Kind != stream.KindRadio {
		t.Fatal("last known good was not preserved")
	}
}
