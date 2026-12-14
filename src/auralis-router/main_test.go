package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectWorldCorruptPEOffsetNoPanic(t *testing.T) {
	tmpDir := t.TempDir()
	corruptExe := filepath.Join(tmpDir, "corrupt.exe")

	// "MZ" header with 0xFFFFFFFF at e_lfanew (offset 0x3C)
	data := make([]byte, 512)
	data[0] = 'M'
	data[1] = 'Z'
	data[0x3C] = 0xFF
	data[0x3D] = 0xFF
	data[0x3E] = 0xFF
	data[0x3F] = 0xFF

	if err := os.WriteFile(corruptExe, data, 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	world, _ := detectWorld(corruptExe)
	if world != WorldWindows {
		t.Fatalf("expected %q, got %q", WorldWindows, world)
	}
}
