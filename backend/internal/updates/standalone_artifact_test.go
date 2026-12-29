package updates

import (
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func standaloneTestDigest(content string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(content)))
}

func standaloneTestCandidate(version, architecture, archive, manifest string) githubRelease {
	release := githubTestRelease(version, false, false, false, false)
	base := releaseDownloadBase + version + "/"
	name := standaloneArchiveName(version, architecture)
	release.Assets = []githubAsset{
		{
			Name:               name,
			State:              "uploaded",
			BrowserDownloadURL: base + name,
			Digest:             "sha256:" + standaloneTestDigest(archive),
		},
		{
			Name:               "SHA256SUMS",
			State:              "uploaded",
			BrowserDownloadURL: base + "SHA256SUMS",
			Digest:             "sha256:" + standaloneTestDigest(manifest),
		},
	}
	return release
}

func TestStandaloneReleaseSelection(t *testing.T) {
	for _, architecture := range []string{"arm64", "amd64"} {
		t.Run(architecture, func(t *testing.T) {
			older := standaloneTestCandidate("v1.7.3", architecture, "archive", "manifest")
			newer := standaloneTestCandidate("v1.7.4", architecture, "archive", "manifest")
			newer.Assets[0].Digest = ""
			server := githubTestServer(t, []githubRelease{newer, older})
			defer server.Close()
			release, found, err := (GitHubClient{
				HTTPClient:             server.Client(),
				ReleasesURL:            server.URL,
				StandaloneArchitecture: architecture,
			}).Latest(t.Context())
			if err != nil || !found || release.Version != "v1.7.3" ||
				release.Architecture != architecture || release.SignatureURL != "" ||
				release.ArchiveSHA256 != standaloneTestDigest("archive") {
				t.Fatalf("selected release = %+v, found=%v, err=%v", release, found, err)
			}
		})
	}
}

func TestStandaloneReleaseRejectsInvalidAssets(t *testing.T) {
	cases := map[string]func(*githubRelease){
		"duplicate archive": func(r *githubRelease) {
			r.Assets = append(r.Assets, r.Assets[0])
		},
		"duplicate manifest": func(r *githubRelease) {
			r.Assets = append(r.Assets, r.Assets[1])
		},
		"manifest missing": func(r *githubRelease) {
			r.Assets = r.Assets[:1]
		},
		"wrong architecture": func(r *githubRelease) {
			r.Assets[0].Name = standaloneArchiveName(r.TagName, "amd64")
		},
		"wrong origin": func(r *githubRelease) {
			r.Assets[0].BrowserDownloadURL = "https://other.example/archive.tar.gz"
		},
		"wrong digest": func(r *githubRelease) {
			r.Assets[1].Digest = "sha256:bad"
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			candidate := standaloneTestCandidate("v1.7.3", "arm64", "archive", "manifest")
			mutate(&candidate)
			if _, found := standaloneRelease(candidate, "arm64"); found {
				t.Fatal("invalid standalone release selected")
			}
		})
	}
}

type standaloneTestTransport func(*http.Request) (*http.Response, error)

func (f standaloneTestTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func TestStandaloneArtifactDownloadsAndVerifies(t *testing.T) {
	const archive = "application archive"
	const version = "v1.7.3"
	const architecture = "arm64"
	entry := standaloneTestDigest(archive) + "  " + standaloneArchiveName(version, architecture) + "\n"

	cases := []struct {
		name               string
		manifest           string
		downloadedArchive  string
		downloadedManifest string
		valid              bool
	}{
		{"valid", entry, archive, entry, true},
		{"archive changed", entry, "different archive", entry, false},
		{"manifest changed", entry, archive, entry + "\n", false},
		{"duplicate manifest entry", entry + entry, archive, entry + entry, false},
		{"wrong checksum", strings.Repeat("0", 64) + entry[64:], archive, strings.Repeat("0", 64) + entry[64:], false},
		{"missing checksum", "irrelevant\n", archive, "irrelevant\n", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidate := standaloneTestCandidate(version, architecture, archive, tc.manifest)
			release, found := standaloneRelease(candidate, architecture)
			if !found {
				t.Fatal("test candidate rejected")
			}
			downloader := StandaloneDownloader{
				Directory:    t.TempDir(),
				Architecture: architecture,
				HTTPClient:             &http.Client{
					Transport: standaloneTestTransport(func(request *http.Request) (*http.Response, error) {
						var content string
						switch request.URL.String() {
						case release.BundleURL:
							content = tc.downloadedArchive
						case release.ChecksumURL:
							content = tc.downloadedManifest
						default:
							return nil, fmt.Errorf("unexpected URL: %s", request.URL)
						}
						return &http.Response{
							StatusCode:    http.StatusOK,
							Status:        "200 OK",
							Body:          io.NopCloser(strings.NewReader(content)),
							ContentLength: int64(len(content)),
						}, nil
					}),
				},
			}
			artifact, err := downloader.Prepare(t.Context(), release)
			if (err == nil) != tc.valid {
				t.Fatalf("Prepare error = %v, valid=%v", err, tc.valid)
			}
			if tc.valid {
				if artifact.BundleBytes != int64(len(archive)) || artifact.ChecksumBytes != int64(len(entry)) ||
					artifact.SignaturePath != "" {
					t.Fatalf("unexpected artifact: %+v", artifact)
				}
				if err := downloader.Cleanup(version); err != nil {
					t.Fatal(err)
				}
			}
			if entries, err := os.ReadDir(downloader.Directory); err != nil || len(entries) != 0 {
				t.Fatalf("download directory after cleanup: %v, %v", entries, err)
			}
		})
	}
}

func TestStandaloneArtifactRejectsCrossArchitecture(t *testing.T) {
	release, found := standaloneRelease(standaloneTestCandidate("v1.7.3", "arm64", "archive", "manifest"), "arm64")
	if !found {
		t.Fatal("test candidate rejected")
	}
	downloader := StandaloneDownloader{Directory: t.TempDir(), Architecture: "amd64"}
	if _, err := downloader.Prepare(t.Context(), release); err == nil {
		t.Fatal("cross-architecture download accepted")
	}
}

func TestStandaloneReplacementInvalidatesPreviousApproval(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	first, _ := standaloneRelease(standaloneTestCandidate("v1.7.3", "arm64", "archive", "manifest"), "arm64")
	second, _ := standaloneRelease(standaloneTestCandidate("v1.7.3", "arm64", "replacement", "manifest"), "arm64")
	controller, _ := newTestController(t, "v1.7.2", &sequenceReleaseSource{
		results: []sourceResult{{release: first, found: true}, {release: second, found: true}},
	}, now)
	controller.SetBundlePreparer(&fakeBundlePreparer{artifact: PreparedArtifact{BundleBytes: 7, ChecksumBytes: 8}})
	if _, err := controller.Check(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Approve(); err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Prepare(t.Context()); err != nil {
		t.Fatal(err)
	}
	state, err := controller.Check(t.Context())
	if err != nil || state.ApprovedAt != nil || state.Download != nil {
		t.Fatalf("replacement retained approval or download: %+v, %v", state, err)
	}
}
