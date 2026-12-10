//go:build !windows

package engine

import "os/exec"

func configureHiddenProcess(_ *exec.Cmd) {
	// No hidden console flags needed on Unix platforms
}
