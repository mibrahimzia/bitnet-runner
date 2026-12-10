//go:build embed_engine

package linux

import "embed"

//go:embed bitnet* *.so*
var BitNetFS embed.FS

// GetFS returns the embedded filesystem containing the Linux binaries
func GetFS() embed.FS {
	return BitNetFS
}
