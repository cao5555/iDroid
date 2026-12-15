// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	_ "embed"
	"os"
	"path/filepath"
)

//go:embed assets/coretypes0047/Info.plist
var coreTypes0047InfoPlist []byte

//go:embed assets/coretypes0047/version.plist
var coreTypes0047VersionPlist []byte

//go:embed assets/coretypes0047/com.apple.macbookpro-dynamic-island-2026-14-space-black.icns
var coreTypes0047SpaceBlackIcns []byte

const coreTypes0047StampVersion = "coretypes-0047-v1\n"

// ensureMacCoreTypes0047 installs CoreTypes-0047.bundle (Mac17,11 / Mac17,13 14-inch
// Dynamic Island MacBook Pro UTType declarations and Space Black icon) into CoreTypes.bundle
// and clears stale LaunchServices/IconServices caches once so lsd/iconservicesd register it.
func ensureMacCoreTypes0047(root string) error {
	stampPath := filepath.Join(root, "System/Library/Caches/idroid/coretypes-0047.stamp")
	libDir := filepath.Join(root, "System/Library/CoreServices/CoreTypes.bundle/Contents/Library")
	bundleDir := filepath.Join(libDir, "CoreTypes-0047.bundle")
	contentsDir := filepath.Join(bundleDir, "Contents")
	resDir := filepath.Join(contentsDir, "Resources")

	if b, err := os.ReadFile(stampPath); err == nil && string(b) == coreTypes0047StampVersion {
		if _, err := os.Stat(filepath.Join(contentsDir, "Info.plist")); err == nil {
			return nil
		}
	}

	_ = os.Chmod(filepath.Join(root, "System/Library/CoreServices/CoreTypes.bundle/Contents"), 0o755)
	_ = os.Chmod(libDir, 0o755)
	if err := os.MkdirAll(resDir, 0o755); err != nil {
		return err
	}
	files := []struct {
		path string
		data []byte
	}{
		{filepath.Join(contentsDir, "Info.plist"), coreTypes0047InfoPlist},
		{filepath.Join(contentsDir, "version.plist"), coreTypes0047VersionPlist},
		{filepath.Join(resDir, "com.apple.macbookpro-dynamic-island-2026-14-space-black.icns"), coreTypes0047SpaceBlackIcns},
		{filepath.Join(resDir, "com.apple.macbookpro-dynamic-island-2026-14-silver.icns"), coreTypes0047SpaceBlackIcns},
	}
	for _, f := range files {
		_ = os.Chmod(f.path, 0o644)
		if err := os.WriteFile(f.path, f.data, 0o644); err != nil {
			return err
		}
	}

	// Clear stale macOS LaunchServices & IconServices caches so lsd/iconservicesd
	// re-scan CoreTypes-0047.bundle on next boot.
	for _, pattern := range []string{
		filepath.Join(root, "private/var/folders/*/*/0/com.apple.LaunchServices.dv/*.csstore"),
		filepath.Join(root, "private/var/folders/*/*/C/com.apple.iconservices/*"),
		filepath.Join(root, "Library/Caches/com.apple.iconservices.store"),
	} {
		matches, _ := filepath.Glob(pattern)
		for _, m := range matches {
			_ = os.RemoveAll(m)
		}
	}

	_ = os.MkdirAll(filepath.Dir(stampPath), 0o755)
	_ = os.WriteFile(stampPath, []byte(coreTypes0047StampVersion), 0o644)
	return nil
}
