//go:build !windows && !unix

package mcp

import "os/exec"

func detach(cmd *exec.Cmd) {}

func hideWindow(cmd *exec.Cmd) {}
