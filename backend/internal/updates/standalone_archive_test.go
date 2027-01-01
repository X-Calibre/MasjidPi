package updates

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type archiveTestEntry struct {
	name string
	data []byte
	kind byte
}

func standaloneELF(machine uint16) []byte {
	// Minimal 64-bit little-endian ELF header for parser tests, not executable
	// code; the worker must never execute these fixtures.
	data := make([]byte, 64)
	copy(data, []byte{0x7f, 'E', 'L', 'F', 2, 1, 1})
	binary.LittleEndian.PutUint16(data[16:], 2)
	binary.LittleEndian.PutUint16(data[18:], machine)
	binary.LittleEndian.PutUint32(data[20:], 1)
	binary.LittleEndian.PutUint16(data[52:], 64)
	binary.LittleEndian.PutUint16(data[54:], 56)
	binary.LittleEndian.PutUint16(data[58:], 64)
	return data
}

func TestStandaloneArchiveExtraction(t *testing.T) {
	const version = "v1.7.3"
	const architecture = "arm64"
	root := "masjidframe-" + version + "-linux-" + architecture
	required := []archiveTestEntry{
		{root + "/VERSION", []byte(version + "\n"), tar.TypeReg},
		{root + "/masjidframe", standaloneELF(183), tar.TypeReg},
		{root + "/default.yaml", []byte("config"), tar.TypeReg},
		{root + "/catalogue.json", []byte("[]"), tar.TypeReg},
		{root + "/frontend/index.html", []byte("html"), tar.TypeReg},
		{root + "/scripts/standalone-update.sh", []byte("worker"), tar.TypeReg},
		{root + "/scripts/packages.sh", []byte("packages"), tar.TypeReg},
		{root + "/scripts/masjidframe.service", []byte("unit"), tar.TypeReg},
		{root + "/scripts/standalone-runtime-transaction.sh", []byte("recovery"), tar.TypeReg},
		{root + "/scripts/standalone-display-monitor.sh", []byte("monitor"), tar.TypeReg},
		{root + "/scripts/standalone-display-install.sh", []byte("installer"), tar.TypeReg},
		{root + "/scripts/masjidframe-display-monitor.service", []byte("monitor service"), tar.TypeReg},
		{root + "/scripts/masjidframe-standalone-recovery.service", []byte("guard"), tar.TypeReg},
	}
	cases := []struct {
		name   string
		change func([]archiveTestEntry) []archiveTestEntry
		valid  bool
	}{
		{"valid", func(e []archiveTestEntry) []archiveTestEntry { return e }, true},
		{"traversal", func(e []archiveTestEntry) []archiveTestEntry {
			return append(e, archiveTestEntry{root + "/../outside", []byte("bad"), tar.TypeReg})
		}, false},
		{"escape workspace", func(e []archiveTestEntry) []archiveTestEntry {
			return append(e, archiveTestEntry{root + "/../../outside", []byte("bad"), tar.TypeReg})
		}, false},
		{"directory traversal", func(e []archiveTestEntry) []archiveTestEntry {
			return append(e, archiveTestEntry{root + "/../../outside/", nil, tar.TypeDir})
		}, false},
		{"nested traversal", func(e []archiveTestEntry) []archiveTestEntry {
			return append(e, archiveTestEntry{root + "/frontend/../outside", []byte("bad"), tar.TypeReg})
		}, false},
		{"noncanonical", func(e []archiveTestEntry) []archiveTestEntry {
			return append(e, archiveTestEntry{root + "/./outside", []byte("bad"), tar.TypeReg})
		}, false},
		{"backslash", func(e []archiveTestEntry) []archiveTestEntry {
			return append(e, archiveTestEntry{root + "/frontend\\outside", []byte("bad"), tar.TypeReg})
		}, false},
		{"dot-dot in filename", func(e []archiveTestEntry) []archiveTestEntry {
			return append(e, archiveTestEntry{root + "/file..txt", []byte("bad"), tar.TypeReg})
		}, false},
		{"valid directory", func(e []archiveTestEntry) []archiveTestEntry {
			return append(e, archiveTestEntry{root + "/extra/", nil, tar.TypeDir}, archiveTestEntry{root + "/extra/file.txt", []byte("ok"), tar.TypeReg})
		}, true},
		{"outside package", func(e []archiveTestEntry) []archiveTestEntry {
			return append(e, archiveTestEntry{"other/file", []byte("bad"), tar.TypeReg})
		}, false},
		{"symlink", func(e []archiveTestEntry) []archiveTestEntry {
			return append(e, archiveTestEntry{root + "/link", nil, tar.TypeSymlink})
		}, false},
		{"hard link", func(e []archiveTestEntry) []archiveTestEntry {
			return append(e, archiveTestEntry{root + "/link", nil, tar.TypeLink})
		}, false},
		{"absolute path", func(e []archiveTestEntry) []archiveTestEntry { return e }, false},
		{"preexisting directory", func(e []archiveTestEntry) []archiveTestEntry { return e }, false},
		{"preexisting symlink", func(e []archiveTestEntry) []archiveTestEntry { return e }, false},
		{"duplicate", func(e []archiveTestEntry) []archiveTestEntry { return append(e, e[0]) }, false},
		{"wrong version", func(e []archiveTestEntry) []archiveTestEntry {
			e[0].data = []byte("v9.9.9")
			return e
		}, false},
		{"wrong CPU", func(e []archiveTestEntry) []archiveTestEntry {
			e[1].data = standaloneELF(62)
			return e
		}, false},
		{"missing worker", func(e []archiveTestEntry) []archiveTestEntry {
			return append(e[:5], e[6:]...)
		}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			directory := t.TempDir()
			outside := filepath.Join(directory, "outside")
			entries := tc.change(append([]archiveTestEntry(nil), required...))
			if tc.name == "absolute path" {
				entries = append(entries, archiveTestEntry{outside, []byte("bad"), tar.TypeReg})
			}
			var buffer bytes.Buffer
			compressed := gzip.NewWriter(&buffer)
			writer := tar.NewWriter(compressed)
			for _, entry := range entries {
				header := &tar.Header{Name: entry.name, Mode: 04755, Size: int64(len(entry.data)), Typeflag: entry.kind}
				if entry.kind == tar.TypeSymlink || entry.kind == tar.TypeLink {
					header.Linkname = outside
				}
				if err := writer.WriteHeader(header); err != nil {
					t.Fatal(err)
				}
				if _, err := writer.Write(entry.data); err != nil {
					t.Fatal(err)
				}
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			if err := compressed.Close(); err != nil {
				t.Fatal(err)
			}
			payload := buffer.String()
			manifest := standaloneTestDigest(payload) + "  " + standaloneArchiveName(version, architecture) + "\n"
			release, found := standaloneRelease(standaloneTestCandidate(version, architecture, payload, manifest), architecture)
			if !found {
				t.Fatal("test candidate rejected")
			}
			archive := filepath.Join(directory, "archive")
			checksum := filepath.Join(directory, "checksum")
			if err := os.WriteFile(archive, []byte(payload), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(checksum, []byte(manifest), 0600); err != nil {
				t.Fatal(err)
			}
			workspace := filepath.Join(directory, "work")
			if err := os.Mkdir(workspace, 0700); err != nil {
				t.Fatal(err)
			}
			switch tc.name {
			case "preexisting directory":
				if err := os.Mkdir(filepath.Join(workspace, root), 0700); err != nil {
					t.Fatal(err)
				}
			case "preexisting symlink":
				// A symlink at the expected package root must not redirect
				// extraction into an existing directory outside the workspace.
				if err := os.Symlink(directory, filepath.Join(workspace, root)); err != nil {
					t.Fatal(err)
				}
			}
			packageRoot, err := extractStandaloneArchive(release, archive, checksum, workspace)
			if (err == nil) != tc.valid {
				t.Fatalf("extract error=%v, valid=%v", err, tc.valid)
			}
			if !tc.valid && packageRoot != "" {
				t.Fatalf("failed extraction returned package root %q", packageRoot)
			}
			if strings.HasPrefix(tc.name, "preexisting ") && !strings.Contains(err.Error(), "workspace is not empty") {
				t.Fatalf("unexpected workspace rejection: %v", err)
			}
			for _, escaped := range []string{outside, filepath.Join(directory, "VERSION"), filepath.Join(workspace, "outside")} {
				if _, err := os.Lstat(escaped); !os.IsNotExist(err) {
					t.Fatalf("unexpected extraction outside package at %q: %v", escaped, err)
				}
			}
			if tc.valid {
				if packageRoot != filepath.Join(workspace, root) {
					t.Fatalf("unexpected package root %q", packageRoot)
				}
				info, err := os.Stat(filepath.Join(packageRoot, "masjidframe"))
				if err != nil || info.Mode().Perm() != 0755 || info.Mode()&os.ModeSetuid != 0 {
					t.Fatalf("unsafe extracted binary mode: %v, %v", info, err)
				}
				if tc.name == "valid directory" {
					data, err := os.ReadFile(filepath.Join(packageRoot, "extra", "file.txt"))
					if err != nil || string(data) != "ok" {
						t.Fatalf("nested file contents: %q, %v", data, err)
					}
				}
			}
		})
	}
}
