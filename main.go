// Opens the embedded shuffler in its own Microsoft Edge window.
//go:build windows

package main

import (
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

func fail(msg string) {
	t, _ := syscall.UTF16PtrFromString(msg)
	c, _ := syscall.UTF16PtrFromString("Rivals 2 Ironman Shuffler")
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), 0x10)
	os.Exit(1)
}

func main() {
	dir := filepath.Join(os.Getenv("LOCALAPPDATA"), "Rivals2Shuffler")
	file := filepath.Join(dir, "index.html")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fail("Couldn't create the app folder: " + err.Error())
	}
	if err := os.WriteFile(file, assemble(latest(filepath.Join(dir, "update.html"))), 0o644); err != nil {
		fail("Couldn't save the app files: " + err.Error())
	}
	link := (&url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(file)}).String()
	for _, root := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LOCALAPPDATA")} {
		edge := filepath.Join(root, "Microsoft", "Edge", "Application", "msedge.exe")
		if _, err := os.Stat(edge); err == nil {
			if exec.Command(edge, "--app="+link, "--user-data-dir="+filepath.Join(dir, "profile"), "--no-first-run", "--window-size=960,900").Start() == nil {
				brandWindow()
				return
			}
		}
	}
	fail("Microsoft Edge wasn't found. You can open this file in any browser instead:\n" + file)
}
