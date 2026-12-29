package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

// fatal shows the error in a dialog: built as a GUI program, the executable
// has no console to print it in when launched from the explorer.
func fatal(err error) {
	fmt.Fprintf(os.Stderr, "metro-planner : %v\n", err)
	text, _ := syscall.UTF16PtrFromString(err.Error())
	title, _ := syscall.UTF16PtrFromString("Create Metro Planner")
	const mbIconError = 0x10
	_, _, _ = syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(
		0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), mbIconError)
	os.Exit(1)
}
