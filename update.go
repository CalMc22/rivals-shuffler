package main

import (
	"bytes"
	_ "embed"
	"io"
	"net/http"
	"os"
	"time"
)

// The pictures stay inside the program; only the page itself is downloaded.
//
//go:embed app.html
var builtIn []byte

//go:embed art.json
var art []byte

var updateURL = "https://raw.githubusercontent.com/CalMc22/rivals-shuffler/main/app.html"

var slot = []byte("const defaults={};")

func valid(p []byte) bool {
	return bytes.Count(p, slot) == 1 && bytes.Contains(p, []byte("</html>"))
}

// latest returns the downloaded page, else the last good download, else the built-in copy.
func latest(cache string) []byte {
	client := http.Client{Timeout: 5 * time.Second}
	if res, err := client.Get(updateURL); err == nil {
		defer res.Body.Close()
		p, err := io.ReadAll(io.LimitReader(res.Body, 5<<20))
		if err == nil && res.StatusCode == 200 && valid(p) {
			os.WriteFile(cache, p, 0o644)
			return p
		}
	}
	if p, err := os.ReadFile(cache); err == nil && valid(p) {
		return p
	}
	return builtIn
}

func assemble(p []byte) []byte {
	full := append([]byte("const defaults="), art...)
	return bytes.Replace(p, slot, append(full, ';'), 1)
}
