package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"wddx-tools/internal/render"
	"wddx-tools/internal/wddx"
)

func runPreview(args []string) int {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: wddx preview <file>")
		return 2
	}
	srcPath, err := filepath.Abs(args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	outPath, err := renderToTemp(srcPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	fmt.Println(outPath)
	openBrowser(outPath)
	return 0
}

// renderToTemp renders the packet to a self-contained HTML file in the OS temp
// directory and returns its path. The file is intentionally left in place; the
// browser needs it to persist after this process exits.
func renderToTemp(srcPath string) (string, error) {
	p, err := wddx.ParseFile(srcPath)
	if err != nil {
		return "", err
	}
	page, err := render.Page(p, filepath.Base(srcPath))
	if err != nil {
		return "", err
	}
	base := strings.TrimSuffix(filepath.Base(srcPath), filepath.Ext(srcPath))
	outPath := filepath.Join(os.TempDir(), fmt.Sprintf("wddx-preview-%s-%d.html", base, os.Getpid()))
	if err := os.WriteFile(outPath, page, 0o644); err != nil {
		return "", err
	}
	return outPath, nil
}

func openBrowser(target string) {
	switch runtime.GOOS {
	case "windows":
		exec.Command("rundll32", "url.dll,FileProtocolHandler", target).Start()
	case "darwin":
		exec.Command("open", target).Start()
	default:
		exec.Command("xdg-open", target).Start()
	}
}
