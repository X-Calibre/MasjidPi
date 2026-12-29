package radio

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/X-Calibre/MasjidFrame/backend/internal/stream"
)

const (
	RemoteURL = "https://raw.githubusercontent.com/X-Calibre/MasjidPi/radio-catalogue/radio-catalogue.json"
	// Same trusted public key as the signed appliance update bundles.
	publicKey         = "RWRA+d+wVFQuXYucgan9IVqoGLCNpcUfCpJKvjFc+fZWW7Wx/x2bVmzf"
	maxCatalogueBytes = 128 * 1024
	maxSignatureBytes = 4096
)

type Document struct {
	SchemaVersion int             `json:"schema_version"`
	Revision      uint64          `json:"revision"`
	Stations      []stream.Stream `json:"stations"`
}

type signedCatalogue struct {
	Payload   []byte `json:"payload"`
	Signature []byte `json:"signature"`
}

type verifier func(context.Context, []byte, []byte) error

// RemoteCatalogue is owned by the scheduled refresh goroutine after Load.
type RemoteCatalogue struct {
	path    string
	current Document
	signed  signedCatalogue
	verify  verifier
}

func NewRemoteCatalogue(path string) *RemoteCatalogue {
	return &RemoteCatalogue{path: path, current: Document{Stations: Catalogue()}, verify: verifyMinisign}
}

func (r *RemoteCatalogue) Stations() []stream.Stream {
	return append([]stream.Stream(nil), r.current.Stations...)
}

func (r *RemoteCatalogue) Load(ctx context.Context) error {
	raw, err := readLimitedFile(r.path, 2*maxCatalogueBytes)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var signed signedCatalogue
	if err := json.Unmarshal(raw, &signed); err != nil {
		return err
	}
	doc, err := r.validate(ctx, signed)
	if err != nil {
		return err
	}
	r.current, r.signed = doc, signed
	return nil
}

func (r *RemoteCatalogue) validate(ctx context.Context, signed signedCatalogue) (Document, error) {
	if len(signed.Payload) == 0 || len(signed.Payload) > maxCatalogueBytes ||
		len(signed.Signature) == 0 || len(signed.Signature) > maxSignatureBytes {
		return Document{}, errors.New("invalid signed radio catalogue size")
	}
	if err := r.verify(ctx, signed.Payload, signed.Signature); err != nil {
		return Document{}, err
	}
	return parseDocument(signed.Payload)
}

var stationID = regexp.MustCompile(`^radio-[a-z0-9]+(-[a-z0-9]+)*$`)

func parseDocument(raw []byte) (Document, error) {
	var doc Document
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&doc); err != nil {
		return doc, err
	}
	if decoder.Decode(new(any)) != io.EOF {
		return doc, errors.New("trailing radio catalogue data")
	}
	if doc.SchemaVersion != 1 || doc.Revision == 0 || len(doc.Stations) == 0 || len(doc.Stations) > 64 {
		return doc, errors.New("invalid radio catalogue schema, revision or station count")
	}
	ids := make(map[string]bool)
	for _, station := range doc.Stations {
		if !stationID.MatchString(station.ID) || len(station.ID) > 80 || ids[station.ID] ||
			station.Kind != stream.KindRadio || strings.TrimSpace(station.Name) == "" ||
			len(station.Name) > 120 || len(station.Location) > 120 ||
			len(station.FallbackURLs) > 4 || len(station.OfflineFingerprints) > 2 {
			return doc, fmt.Errorf("invalid radio station %q", station.ID)
		}
		ids[station.ID] = true
		seen := make(map[string]bool)
		for _, endpoint := range append([]string{station.URL}, station.FallbackURLs...) {
			u, err := url.Parse(endpoint)
			if err != nil || len(endpoint) > 2048 || u.Hostname() == "" ||
				(u.Scheme != "http" && u.Scheme != "https") || u.User != nil ||
				u.Fragment != "" || strings.TrimSpace(endpoint) != endpoint || seen[endpoint] {
				return doc, fmt.Errorf("invalid or duplicate endpoint for %q", station.ID)
			}
			seen[endpoint] = true
		}
		for _, fp := range station.OfflineFingerprints {
			if err := ValidateFingerprint(fp); err != nil {
				return doc, fmt.Errorf("%s: %w", station.ID, err)
			}
		}
	}
	// Do not silently invalidate appliance selections.
	for _, builtIn := range Catalogue() {
		if !ids[builtIn.ID] {
			return doc, fmt.Errorf("missing existing station %q", builtIn.ID)
		}
	}
	return doc, nil
}

func verifyMinisign(ctx context.Context, payload, sig []byte) error {
	dir, err := os.MkdirTemp("", "masjidframe-radio-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	dataFile, sigFile := filepath.Join(dir, "catalogue"), filepath.Join(dir, "catalogue.minisig")
	if err := os.WriteFile(dataFile, payload, 0600); err != nil {
		return err
	}
	if err := os.WriteFile(sigFile, sig, 0600); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := exec.CommandContext(ctx, "minisign", "-Vm", dataFile, "-x", sigFile, "-P", publicKey, "-q").Run(); err != nil {
		return fmt.Errorf("radio catalogue signature verification failed: %w", err)
	}
	return nil
}

func readLimitedFile(path string, limit int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return readLimited(f, limit)
}

func readLimited(reader io.Reader, limit int64) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if int64(len(raw)) > limit {
		return nil, errors.New("radio catalogue exceeds size limit")
	}
	return raw, err
}

func (r *RemoteCatalogue) Refresh(ctx context.Context) (bool, error) {
	client := &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	get := func(endpoint string, maxBytes int64) ([]byte, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return nil, err
		}
		response, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("radio catalogue HTTP %d", response.StatusCode)
		}
		return readLimited(response.Body, maxBytes)
	}
	payload, err := get(RemoteURL, maxCatalogueBytes)
	if err != nil {
		return false, err
	}
	sig, err := get(RemoteURL+".minisig", maxSignatureBytes)
	if err != nil {
		return false, err
	}
	return r.accept(ctx, signedCatalogue{Payload: payload, Signature: sig})
}

func (r *RemoteCatalogue) accept(ctx context.Context, signed signedCatalogue) (bool, error) {
	doc, err := r.validate(ctx, signed)
	if err != nil {
		return false, err
	}
	if doc.Revision < r.current.Revision ||
		(doc.Revision == r.current.Revision && !bytes.Equal(signed.Payload, r.signed.Payload)) {
		return false, errors.New("radio catalogue revision rollback or conflict")
	}
	if doc.Revision == r.current.Revision {
		return false, nil
	}
	// Also preserve IDs introduced in a previous signed catalogue.
	ids := make(map[string]bool)
	for _, station := range doc.Stations {
		ids[station.ID] = true
	}
	for _, station := range r.current.Stations {
		if !ids[station.ID] {
			return false, fmt.Errorf("missing previously published station %q", station.ID)
		}
	}
	raw, err := json.Marshal(signed)
	if err != nil {
		return false, err
	}
	f, err := os.CreateTemp(filepath.Dir(r.path), ".radio-catalogue-")
	if err != nil {
		return false, err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(raw); err != nil {
		f.Close()
		return false, err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return false, err
	}
	if err := f.Close(); err != nil {
		return false, err
	}
	if err := os.Rename(f.Name(), r.path); err != nil {
		return false, err
	}
	r.current, r.signed = doc, signed
	return true, nil
}
