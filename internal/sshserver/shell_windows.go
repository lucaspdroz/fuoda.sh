//go:build windows

package sshserver

import (
	"io"
	"os"
	"os/exec"
	"syscall"

	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/x/conpty"
	"golang.org/x/sys/windows"
)

// defaultShell prefere PowerShell 7 (pwsh), depois o Windows PowerShell e por fim o cmd.
// A variável FUODA_SHELL sobrescreve a escolha.
func defaultShell() string {
	if sh := os.Getenv("FUODA_SHELL"); sh != "" {
		return sh
	}
	for _, name := range []string{"pwsh.exe", "powershell.exe"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	if comspec := os.Getenv("ComSpec"); comspec != "" {
		return comspec
	}
	return `C:\Windows\System32\cmd.exe`
}

// runShell abre o shell num pseudo-console (ConPTY) ligado à sessão SSH e bloqueia até ele sair.
func runShell(s ssh.Session, ptyReq ssh.Pty, winCh <-chan ssh.Window, env []string) error {
	w, h := ptyReq.Window.Width, ptyReq.Window.Height
	if w <= 0 || h <= 0 {
		w, h = 80, 25
	}
	cpty, err := conpty.New(w, h, 0)
	if err != nil {
		return err
	}
	defer cpty.Close()

	shell := defaultShell()
	home, _ := os.UserHomeDir()
	_, handle, err := cpty.Spawn(shell, []string{shell}, &syscall.ProcAttr{Dir: home, Env: env})
	if err != nil {
		return err
	}
	proc := windows.Handle(handle)
	defer windows.CloseHandle(proc)

	go func() {
		for win := range winCh {
			_ = cpty.Resize(win.Width, win.Height)
		}
	}()
	go func() { _, _ = io.Copy(cpty, s) }()
	go func() { _, _ = io.Copy(s, cpty) }()

	// Encerra o shell se o cliente desconectar.
	go func() {
		<-s.Context().Done()
		_ = windows.TerminateProcess(proc, 1)
	}()

	_, _ = windows.WaitForSingleObject(proc, windows.INFINITE)
	return nil
}
