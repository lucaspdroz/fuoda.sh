//go:build !windows

package sshserver

import (
	"io"
	"os/exec"
	"runtime"

	"github.com/charmbracelet/ssh"
	"github.com/creack/pty"
)

func defaultShell() string {
	if runtime.GOOS == "darwin" {
		return "/bin/zsh"
	}
	return "/bin/bash"
}

// runShell abre o shell do sistema num PTY ligado à sessão SSH e bloqueia até ele sair.
func runShell(s ssh.Session, ptyReq ssh.Pty, winCh <-chan ssh.Window, env []string) error {
	cmd := exec.Command(defaultShell())
	cmd.Env = env

	ptmx, err := pty.StartWithSize(cmd, &pty.Winsize{
		Rows: uint16(ptyReq.Window.Height),
		Cols: uint16(ptyReq.Window.Width),
	})
	if err != nil {
		return err
	}
	defer ptmx.Close()

	go func() {
		for win := range winCh {
			_ = pty.Setsize(ptmx, &pty.Winsize{
				Rows: uint16(win.Height),
				Cols: uint16(win.Width),
			})
		}
	}()

	go func() { _, _ = io.Copy(ptmx, s) }()
	_, _ = io.Copy(s, ptmx)

	_ = cmd.Wait()
	return nil
}
