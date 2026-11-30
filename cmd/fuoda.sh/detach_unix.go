//go:build !windows

package main

import "syscall"

// detachedProcAttr desacopla o processo de áudio da sessão do terminal.
func detachedProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setsid: true}
}
