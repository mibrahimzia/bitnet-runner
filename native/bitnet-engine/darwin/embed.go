//go:build embed_engine

package darwin

import "embed"

//go:embed bitnet* *.dylib
var BitNetFS embed.FS

// GetFS returns the embedded filesystem containing the macOS binaries
func GetFS() embed.FS {
	return BitNetFS
}
