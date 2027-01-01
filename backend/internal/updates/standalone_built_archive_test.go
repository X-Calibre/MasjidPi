package updates

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// This test runs after the shared release packager, both on pull requests
// (with a never-published fixture version) and before stable publication.
// The digests model the GitHub API metadata without making network requests.
// It verifies the actual archives, never runs any included installer, and
// does not imply an OS upgrade or hardware test has passed.
func TestBuiltStandaloneReleaseArchives(t *testing.T) {
	directory := os.Getenv("MASJIDFRAME_TEST_RELEASE_DIR")
	version := os.Getenv("MASJIDFRAME_TEST_RELEASE_VERSION")
	if directory == "" && version == "" {
		t.Skip("requires archives from the shared release packager")
	}
	if directory == "" || version == "" {
		t.Fatal("both release test environment variables are required")
	}
	if _, err := ParseStableVersion(version); err != nil {
		t.Fatalf("expected stable-shaped archive fixture: %v", err)
	}

	manifest := filepath.Join(directory, "SHA256SUMS")
	manifestDigest := builtFileDigest(t, manifest)
	for _, architecture := range []string{"amd64", "arm64"} {
		t.Run(architecture, func(t *testing.T) {
			name := standaloneArchiveName(version, architecture)
			archive := filepath.Join(directory, name)
			release := Release{
				Version:        version,
				Architecture:   architecture,
				BundleURL:      releaseDownloadBase + version + "/" + name,
				ChecksumURL:    releaseDownloadBase + version + "/SHA256SUMS",
				ArchiveSHA256:  builtFileDigest(t, archive),
				ChecksumSHA256: manifestDigest,
			}
			packageRoot, err := extractStandaloneArchive(release, archive, manifest, t.TempDir())
			if err != nil {
				t.Fatalf("actual release archive rejected by worker: %v", err)
			}
			// The extracted native binary must report the exact version, not
			// merely contain a VERSION file with the expected value.
			if runtime.GOOS == "linux" && runtime.GOARCH == architecture {
				output, err := exec.Command(filepath.Join(packageRoot, "masjidframe"), "--version").CombinedOutput()
				if err != nil || strings.TrimSpace(string(output)) != version {
					t.Fatalf("native release binary version: %q, error: %v", output, err)
				}
			}
		})
	}
}

func builtFileDigest(t *testing.T, path string) string {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(hash.Sum(nil))
}
