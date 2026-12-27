package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCollectAssets(t *testing.T) {
	buildDir := t.TempDir()
	put := func(rel, content string) {
		p := filepath.Join(buildDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	put("darwin-amd64/ndor-amd64.dmg", "dmg-amd64")
	put("darwin-arm64/ndor-arm64.dmg", "dmg-arm64")
	put("darwin-universal/ndor-universal.dmg", "dmg-uni")
	put("darwin-arm64/app-256x256.png", "mac-icon-ignored")
	put("windows-amd64/ndor-setup-0.4.0-amd64.exe", "win-amd64")
	put("windows-arm64/ndor-setup-0.4.0-arm64.exe", "win-arm64")
	put("windows-amd64/ndor.exe", "bare-exe")
	put("linux-amd64/ndor_0.4.0_amd64.deb", "deb-amd64")
	put("linux-arm64/ndor-0.4.0-1.aarch64.rpm", "rpm-arm64")
	put("linux-amd64/ndor-linux-amd64.tar.gz", "tar-amd64")
	put("linux-amd64/PKGBUILD", "pkgbuild-amd64")
	put("linux-arm64/PKGBUILD", "pkgbuild-arm64")
	put("linux-amd64/PKGBUILD.bak", "pkgbuild-bak")
	put("linux-amd64/ndor-256x256.png", "icon256-amd64")
	put("linux-arm64/ndor-256x256.png", "icon256-arm64")
	put("linux-amd64/ndor-512x512.png", "icon512")
	put("linux-amd64/install.sh", "script")
	put("linux-amd64/ndor.AppImage", "appimage")
	put("linux-amd64/icons/hicolor/app-256x256.png", "nested-icon")
	put("other/leftover.dmg", "stale-dmg")

	files := collectAssets(buildDir)
	var names []string
	for _, f := range files {
		names = append(names, filepath.Base(f))
	}
	want := []string{
		"PKGBUILD-linux-amd64", "PKGBUILD-linux-arm64",
		"ndor-0.4.0-1.aarch64.rpm", "ndor-linux-amd64.tar.gz",
		"ndor-amd64.dmg", "ndor-arm64.dmg", "ndor-universal.dmg",
		"ndor-setup-0.4.0-amd64.exe", "ndor-setup-0.4.0-arm64.exe",
		"ndor-256x256.png", "ndor-512x512.png", "ndor_0.4.0_amd64.deb",
	}
	slices.Sort(want)
	if !slices.Equal(names, want) {
		t.Fatalf("collected names =\n%v\nwant\n%v", names, want)
	}
	for _, f := range files {
		if _, err := os.Stat(f); err != nil {
			t.Fatalf("collected file missing: %v", err)
		}
	}
	if b, err := os.ReadFile(filepath.Join(buildDir, "PKGBUILD-linux-arm64")); err != nil || string(b) != "pkgbuild-arm64" {
		t.Fatalf("PKGBUILD copy = %q, %v", b, err)
	}
}

func TestWriteSums(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a-setup.exe")
	b := filepath.Join(dir, "b.dmg")
	if err := os.WriteFile(a, []byte("aaa"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("bbb"), 0o644); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(dir, "SHA256SUMS.txt")
	if err := writeSums([]string{b, a}, dst); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	want := []string{
		fmt.Sprintf("%x  a-setup.exe", sha256.Sum256([]byte("aaa"))),
		fmt.Sprintf("%x  b.dmg", sha256.Sum256([]byte("bbb"))),
	}
	if !slices.Equal(lines, want) {
		t.Fatalf("SHA256SUMS =\n%v\nwant\n%v", lines, want)
	}
}
