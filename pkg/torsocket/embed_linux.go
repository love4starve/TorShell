//go:build !windows

package torsocket

import (
	_ "embed"
	"os"
	"path/filepath"
)

//go:embed bin/tor
var torBinary []byte

func ExtractEmbeddedTor() (string, error) {
	tempDir, err := os.MkdirTemp("", "tor-runtime-*")
	if err != nil {
		return "", err
	}

	torPath := filepath.Join(tempDir, "tor")
	if err := os.WriteFile(torPath, torBinary, 0755); err != nil {
		return "", err
	}

	return torPath, nil
}
