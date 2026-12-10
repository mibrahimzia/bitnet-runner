//go:build !embed_engine

package darwin

import "embed"

var emptyFS embed.FS

// GetFS returns an empty FS when macOS binaries are not embedded at build time
func GetFS() embed.FS {
	return emptyFS
}
