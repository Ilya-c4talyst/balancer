package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	port := flag.String("port", "8082", "port to listen on")
	flag.Parse()

	name := fmt.Sprintf("backend-%s", *port)
	requests := 0

	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "OK")
	})

	failing := false

	mux.HandleFunc("/fail", func(w http.ResponseWriter, r *http.Request) {
		failing = true
		log.Printf("[%s] now returning 500 on all requests", name)
		fmt.Fprintln(w, "now failing")
	})

	mux.HandleFunc("/recover", func(w http.ResponseWriter, r *http.Request) {
		failing = false
		log.Printf("[%s] recovered", name)
		fmt.Fprintln(w, "recovered")
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		requests++
		log.Printf("[%s] %s %s (total: %d)", name, r.Method, r.URL.Path, requests)
		fmt.Fprintf(w, "Hello from %s | path: %s | time: %s\n", name, r.URL.Path, time.Now().Format("15:04:05"))
	})

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if failing && r.URL.Path != "/fail" && r.URL.Path != "/recover" {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprintf(w, "[%s] I am failing\n", name)
			return
		}
		mux.ServeHTTP(w, r)
	})

	addr := ":" + *port
	log.Printf("[%s] starting on %s", name, addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Printf("failed: %v", err)
		os.Exit(1)
	}
}
