//go:build windows

package main

import (
	"os"
	"syscall"
)

// attachParentConsole connects the output of this windows-subsystem program to the terminal that
// started it, so the startup line (addresses and ports) can be read. It does nothing when there is
// no parent terminal.
func attachParentConsole() {
	k32 := syscall.NewLazyDLL("kernel32.dll")
	const attachParentProcess = ^uintptr(0) // (DWORD)-1
	if r, _, _ := k32.NewProc("AttachConsole").Call(attachParentProcess); r == 0 {
		return
	}
	if f, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
		os.Stdout, os.Stderr = f, f
	}
}
