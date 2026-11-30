package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"

	"fuoda.sh/internal/config"
)

// connectCommand roda o cliente ssh do sistema no terminal atual e, ao final,
// toca "success" (saída 0) ou "error" (qualquer outra), saindo com o mesmo código do ssh.
//
//	fuoda.sh connect [--volume N] [--] <argumentos do ssh>
func connectCommand(args []string) error {
	volume := 100
	for len(args) > 0 {
		a := args[0]
		if a == "--" {
			args = args[1:]
			break
		}
		name, val, hasVal := strings.Cut(strings.TrimLeft(a, "-"), "=")
		if !strings.HasPrefix(a, "-") || name != "volume" {
			break
		}
		if !hasVal {
			if len(args) < 2 {
				return errors.New("--volume precisa de um valor")
			}
			val, args = args[1], args[1:]
		}
		v, err := strconv.Atoi(val)
		if err != nil || v < 0 || v > 100 {
			return errors.New("volume deve estar entre 0 e 100")
		}
		volume = v
		args = args[1:]
	}
	if len(args) == 0 {
		return errors.New("uso: fuoda.sh connect [--volume N] [--] <argumentos do ssh>")
	}

	sshBin := os.Getenv("FUODA_SSH")
	if sshBin == "" {
		sshBin = "ssh"
	}
	sshPath, err := exec.LookPath(sshBin)
	if err != nil {
		return fmt.Errorf("cliente ssh não encontrado (%s); instale o OpenSSH ou defina FUODA_SSH", sshBin)
	}

	// Ctrl+C é para o ssh, não para o fuoda: sem isso o som final não tocaria.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	defer signal.Stop(sig)

	restoreConsole := useUTF8Console()
	cmd := exec.Command(sshPath, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr

	code := 0
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			restoreConsole()
			return err
		}
		code = exitErr.ExitCode()
	}
	restoreConsole()

	event := "success"
	if code != 0 {
		event = "error"
	}
	if name, err := config.EventFile(event); err == nil {
		if path, err := resolveAudio(name); err == nil {
			_ = launch(path, volume, false)
		}
	}
	os.Exit(code)
	return nil
}
