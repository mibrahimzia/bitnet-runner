//go:build !embed_engine

package windows

import "embed"

var emptyFS embed.FS

// GetFS returns an empty FS when binaries are not embedded at build time
func GetFS() embed.FS {
	return emptyFS
}
