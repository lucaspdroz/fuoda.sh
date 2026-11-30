//go:build windows

package main

import "golang.org/x/sys/windows"

const cpUTF8 = 65001

// useUTF8Console coloca o console em UTF-8 (equivalente a "chcp 65001") enquanto
// o ssh roda, para acentos, bordas e emojis vindos do servidor não virarem lixo
// nas code pages legadas (437/850). Devolve uma função que restaura o estado anterior.
func useUTF8Console() (restore func()) {
	in, errIn := windows.GetConsoleCP()
	out, errOut := windows.GetConsoleOutputCP()
	if errIn != nil || errOut != nil {
		return func() {} // stdin/stdout não são um console (pipe, mintty etc.)
	}
	_ = windows.SetConsoleCP(cpUTF8)
	_ = windows.SetConsoleOutputCP(cpUTF8)
	return func() {
		_ = windows.SetConsoleCP(in)
		_ = windows.SetConsoleOutputCP(out)
	}
}
