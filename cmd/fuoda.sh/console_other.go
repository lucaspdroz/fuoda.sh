//go:build !windows

package main

func useUTF8Console() (restore func()) { return func() {} }
