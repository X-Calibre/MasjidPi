package updates

import (
	"archive/tar"
	"compress/gzip"
	"debug/elf"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const (
	maxExpandedStandaloneBytes = int64(256 << 20)
	maxStandaloneEntries       = 20000
)

// extractStandaloneArchive re-verifies the exact approved files and extracts
// only directories and ordinary files beneath the expected package root.
// The caller owns and removes the private, otherwise empty workspace.
func extractStandaloneArchive(release Release, archivePath, manifestPath, workspace string) (string, error) {
	if err := verifyStandaloneArtifact(release, archivePath, manifestPath); err != nil {
		return "", err
	}
	if err := requireFreeSpace(workspace, uint64(maxExpandedStandaloneBytes)); err != nil {
		return "", err
	}
	// Confine all extraction operations to the opened directory, even if a
	// path component is replaced with a symlink. The worker supplies a private
	// temporary directory; reject any pre-existing contents rather than reuse them.
	workspaceRoot, err := os.OpenRoot(workspace)
	if err != nil {
		return "", err
	}
	defer workspaceRoot.Close()
	entries, err := fs.ReadDir(workspaceRoot.FS(), ".")
	if err != nil {
		return "", err
	}
	if len(entries) != 0 {
		return "", fmt.Errorf("updates: standalone extraction workspace is not empty")
	}
	archive, err := os.Open(archivePath)
	if err != nil {
		return "", err
	}
	defer archive.Close()
	compressed, err := gzip.NewReader(archive)
	if err != nil {
		return "", err
	}
	defer compressed.Close()
	reader := tar.NewReader(compressed)
	root := strings.TrimSuffix(standaloneArchiveName(release.Version, release.Architecture), ".tar.gz")
	seen := make(map[string]bool)
	var expanded int64
	for {
		header, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("updates: read standalone archive: %w", err)
		}
		// Release archives never need dot-dot in an entry name. Reject it
		// before normalization, in addition to the canonical package-root check.
		if strings.Contains(header.Name, "..") {
			return "", fmt.Errorf("updates: invalid standalone archive path %q", header.Name)
		}
		name := strings.TrimSuffix(header.Name, "/")
		if name == "" || name != path.Clean(name) || strings.Contains(name, "\\") ||
			!filepath.IsLocal(filepath.FromSlash(name)) ||
			(name != root && !strings.HasPrefix(name, root+"/")) {
			return "", fmt.Errorf("updates: invalid standalone archive path %q", header.Name)
		}
		if seen[name] || len(seen) >= maxStandaloneEntries {
			return "", fmt.Errorf("updates: duplicate or excessive archive entries")
		}
		seen[name] = true
		target := filepath.FromSlash(name)
		switch header.Typeflag {
		case tar.TypeDir:
			if header.Size != 0 {
				return "", fmt.Errorf("updates: invalid archive directory size")
			}
			if err := workspaceRoot.MkdirAll(target, 0755); err != nil {
				return "", err
			}
		case tar.TypeReg:
			if name == root || header.Size < 0 || header.Size > maxExpandedStandaloneBytes-expanded {
				return "", fmt.Errorf("updates: standalone archive exceeds expanded size limit")
			}
			expanded += header.Size
			if err := workspaceRoot.MkdirAll(filepath.Dir(target), 0755); err != nil {
				return "", err
			}
			mode := os.FileMode(0644)
			if header.Mode&0111 != 0 {
				mode = 0755
			}
			file, err := workspaceRoot.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
			if err != nil {
				return "", err
			}
			_, copyErr := io.CopyN(file, reader, header.Size)
			closeErr := file.Close()
			if copyErr != nil {
				return "", copyErr
			}
			if closeErr != nil {
				return "", closeErr
			}
		default:
			return "", fmt.Errorf("updates: unsupported archive entry type for %q", header.Name)
		}
	}
	packageRoot := filepath.Join(workspace, root)
	if err := validateStandalonePackage(packageRoot, release); err != nil {
		return "", err
	}
	return packageRoot, nil
}

func validateStandalonePackage(root string, release Release) error {
	for _, name := range []string{
		"VERSION", "masjidframe", "default.yaml", "catalogue.json", "frontend/index.html",
		"scripts/standalone-update.sh", "scripts/packages.sh", "scripts/masjidframe.service",
		"scripts/standalone-runtime-transaction.sh", "scripts/masjidframe-standalone-recovery.service",
		"scripts/standalone-display-monitor.sh", "scripts/standalone-display-install.sh", "scripts/masjidframe-display-monitor.service",
	} {
		info, err := os.Lstat(filepath.Join(root, name))
		if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			return fmt.Errorf("updates: standalone release missing required file %s", name)
		}
	}
	version, err := os.ReadFile(filepath.Join(root, "VERSION"))
	if err != nil || strings.TrimSpace(string(version)) != release.Version {
		return fmt.Errorf("updates: standalone package version does not match approved release")
	}
	binaryPath := filepath.Join(root, "masjidframe")
	info, err := os.Stat(binaryPath)
	if err != nil || info.Mode().Perm()&0111 == 0 {
		return fmt.Errorf("updates: standalone package binary is not executable")
	}
	binary, err := elf.Open(binaryPath)
	if err != nil {
		return fmt.Errorf("updates: invalid standalone release executable: %w", err)
	}
	defer binary.Close()
	machine := elf.EM_X86_64
	if release.Architecture == "arm64" {
		machine = elf.EM_AARCH64
	}
	if binary.Class != elf.ELFCLASS64 || binary.Machine != machine || binary.Data != elf.ELFDATA2LSB ||
		(binary.Type != elf.ET_EXEC && binary.Type != elf.ET_DYN) {
		return fmt.Errorf("updates: standalone package executable does not match approved architecture")
	}
	return nil
}
