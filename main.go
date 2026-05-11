// Package main is the entry point for the LicenseLeak canary repo.
//
// This binary intentionally does almost nothing — the point of this
// repo is to be SCANNED, not to run. See README.md for what it's for.
package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "licenseleak canary: ok")
	})
	_ = http.ListenAndServe(":8080", nil)
}
