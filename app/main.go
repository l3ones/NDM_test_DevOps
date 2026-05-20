package main

import (
	"fmt"
	"net/http"
	"sort"
)

func handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")

	fmt.Fprintf(w, "=== Request Headers ===\n\n")

	headers := make([]string, 0, len(r.Header))
	for k := range r.Header {
		headers = append(headers, k)
	}
	sort.Strings(headers)

	for _, k := range headers {
		for _, v := range r.Header[k] {
			fmt.Fprintf(w, "%s: %s\n", k, v)
		}
	}

	fmt.Fprintf(w, "\n=== Remote Addr ===\n\n")
	fmt.Fprintf(w, "RemoteAddr: %s\n", r.RemoteAddr)
}

func main() {
	http.HandleFunc("/", handler)
	fmt.Println("Starting server on :8080")
	http.ListenAndServe(":8080", nil)
}