package updates

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const (
	maxStandaloneArchiveBytes = int64(128 << 20)
	maxChecksumBytes          = int64(64 << 10)
	releaseDownloadBase       = "https://github.com/X-Calibre/MasjidPi/releases/download/"
)

func supportedStandaloneArchitecture(architecture string) bool {
	return architecture == "arm64" || architecture == "amd64"
}

func standaloneArchiveName(version, architecture string) string {
	return fmt.Sprintf("masjidframe-%s-linux-%s.tar.gz", version, architecture)
}

func digestHex(value string) (string, bool) {
	if len(value) != sha256.Size*2 || strings.ToLower(value) != value {
		return "", false
	}
	_, err := hex.DecodeString(value)
	return value, err == nil
}

func githubDigest(value string) (string, bool) {
	if !strings.HasPrefix(value, "sha256:") {
		return "", false
	}
	return digestHex(strings.TrimPrefix(value, "sha256:"))
}

func validateStandaloneRelease(release Release) error {
	if _, err := ParseStableVersion(release.Version); err != nil {
		return err
	}
	if !supportedStandaloneArchitecture(release.Architecture) {
		return fmt.Errorf("updates: unsupported standalone architecture %q", release.Architecture)
	}
	archive := standaloneArchiveName(release.Version, release.Architecture)
	base := releaseDownloadBase + release.Version + "/"
	if release.BundleURL != base+archive || release.ChecksumURL != base+"SHA256SUMS" || release.SignatureURL != "" {
		return fmt.Errorf("updates: standalone release assets must belong to the approved GitHub release")
	}
	if _, ok := digestHex(release.ArchiveSHA256); !ok {
		return fmt.Errorf("updates: standalone archive SHA-256 digest missing or invalid")
	}
	if _, ok := digestHex(release.ChecksumSHA256); !ok {
		return fmt.Errorf("updates: standalone checksum manifest SHA-256 digest missing or invalid")
	}
	return nil
}

// sameArtifact detects a replaced asset even when its version number has not
// changed. Approval and verification for one artifact cannot be reused for a
// different architecture, package or integrity identity.
func sameArtifact(left, right Release) bool {
	return left.Version == right.Version &&
		left.Architecture == right.Architecture &&
		left.BundleURL == right.BundleURL &&
		left.SignatureURL == right.SignatureURL &&
		left.ArchiveSHA256 == right.ArchiveSHA256 &&
		left.ChecksumURL == right.ChecksumURL &&
		left.ChecksumSHA256 == right.ChecksumSHA256
}

func standaloneRelease(candidate githubRelease, architecture string) (Release, bool) {
	archiveName := standaloneArchiveName(candidate.TagName, architecture)
	var archive, manifest githubAsset
	archiveCount, manifestCount := 0, 0
	for _, asset := range candidate.Assets {
		if asset.State != "uploaded" {
			continue
		}
		switch asset.Name {
		case archiveName:
			archive = asset
			archiveCount++
		case "SHA256SUMS":
			manifest = asset
			manifestCount++
		}
	}
	if archiveCount != 1 || manifestCount != 1 {
		return Release{}, false
	}
	archiveDigest, archiveOK := githubDigest(archive.Digest)
	manifestDigest, manifestOK := githubDigest(manifest.Digest)
	if !archiveOK || !manifestOK {
		return Release{}, false
	}
	release := Release{
		Version:        candidate.TagName,
		PublishedAt:    candidate.PublishedAt.UTC(),
		PageURL:        candidate.HTMLURL,
		BundleURL:      archive.BrowserDownloadURL,
		Architecture:   architecture,
		ArchiveSHA256:  archiveDigest,
		ChecksumURL:    manifest.BrowserDownloadURL,
		ChecksumSHA256: manifestDigest,
	}
	return release, validateStandaloneRelease(release) == nil
}

// StandaloneDownloader uses the existing bounded HTTPS download implementation
// but verifies application archives against both the GitHub release API digests
// and the exact archive entry in the release checksum manifest.
type StandaloneDownloader struct {
	Directory    string
	Architecture string
	HTTPClient   *http.Client
}

func (d StandaloneDownloader) paths(version string) (string, string, error) {
	if _, err := ParseStableVersion(version); err != nil {
		return "", "", err
	}
	if !supportedStandaloneArchitecture(d.Architecture) || d.Directory == "" {
		return "", "", fmt.Errorf("updates: standalone download architecture or directory is invalid")
	}
	archive := filepath.Join(d.Directory, standaloneArchiveName(version, d.Architecture))
	return archive, archive + ".SHA256SUMS", nil
}

func (d StandaloneDownloader) Prepare(ctx context.Context, release Release) (PreparedArtifact, error) {
	if err := validateStandaloneRelease(release); err != nil {
		return PreparedArtifact{}, err
	}
	if release.Architecture != d.Architecture {
		return PreparedArtifact{}, fmt.Errorf("updates: standalone release does not match the running architecture")
	}
	archivePath, manifestPath, err := d.paths(release.Version)
	if err != nil {
		return PreparedArtifact{}, err
	}
	if err := os.MkdirAll(d.Directory, 0700); err != nil {
		return PreparedArtifact{}, err
	}
	downloader := Downloader{Directory: d.Directory, HTTPClient: d.HTTPClient}
	verified := false
	defer func() {
		if !verified {
			_ = d.Cleanup(release.Version)
		}
	}()
	archiveBytes, err := downloader.download(ctx, release.BundleURL, archivePath, maxStandaloneArchiveBytes)
	if err != nil {
		return PreparedArtifact{}, err
	}
	manifestBytes, err := downloader.download(ctx, release.ChecksumURL, manifestPath, maxChecksumBytes)
	if err != nil {
		return PreparedArtifact{}, err
	}
	if err := verifyStandaloneArtifact(release, archivePath, manifestPath); err != nil {
		return PreparedArtifact{}, err
	}
	verified = true
	return PreparedArtifact{
		BundlePath:    archivePath,
		ChecksumPath:  manifestPath,
		BundleBytes:   archiveBytes,
		ChecksumBytes: manifestBytes,
	}, nil
}

func (d StandaloneDownloader) Cleanup(version string) error {
	archive, manifest, err := d.paths(version)
	if err != nil {
		return err
	}
	var cleanupErr error
	for _, name := range []string{archive, manifest} {
		if err := os.Remove(name); err != nil && !errors.Is(err, os.ErrNotExist) {
			cleanupErr = errors.Join(cleanupErr, err)
		}
	}
	return cleanupErr
}

// verifyStandaloneArtifact is also used immediately before executing any
// extracted installer. A verified download record alone is not sufficient.
func verifyStandaloneArtifact(release Release, archivePath, manifestPath string) error {
	if err := validateStandaloneRelease(release); err != nil {
		return err
	}
	if err := verifyFileSHA256(manifestPath, release.ChecksumSHA256, maxChecksumBytes); err != nil {
		return fmt.Errorf("updates: checksum manifest: %w", err)
	}
	manifest, err := os.Open(manifestPath)
	if err != nil {
		return err
	}
	defer manifest.Close()

	expectedName := standaloneArchiveName(release.Version, release.Architecture)
	matches := 0
	scanner := bufio.NewScanner(io.LimitReader(manifest, maxChecksumBytes))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 || strings.TrimPrefix(fields[1], "*") != expectedName {
			continue
		}
		matches++
		if len(fields) != 2 || fields[0] != release.ArchiveSHA256 {
			return fmt.Errorf("updates: checksum manifest disagrees with the selected archive digest")
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("updates: read checksum manifest: %w", err)
	}
	if matches != 1 {
		return fmt.Errorf("updates: checksum manifest must contain exactly one entry for %s", expectedName)
	}
	if err := verifyFileSHA256(archivePath, release.ArchiveSHA256, maxStandaloneArchiveBytes); err != nil {
		return fmt.Errorf("updates: standalone archive: %w", err)
	}
	return nil
}

func verifyFileSHA256(path, expected string, limit int64) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return fmt.Errorf("invalid file type or size")
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	hasher := sha256.New()
	n, err := io.Copy(hasher, io.LimitReader(file, limit+1))
	if err != nil {
		return err
	}
	if n > limit || hex.EncodeToString(hasher.Sum(nil)) != expected {
		return fmt.Errorf("SHA-256 verification failed")
	}
	return nil
}
