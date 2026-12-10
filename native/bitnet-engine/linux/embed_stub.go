//go:build !embed_engine

package linux

import "embed"

var emptyFS embed.FS

// GetFS returns an empty FS when Linux binaries are not embedded at build time
func GetFS() embed.FS {
	return emptyFS
}
