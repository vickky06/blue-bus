package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"blue-bus/bus"
	"blue-bus/sessions"
	"blue-bus/store"
)

func main() {
	port := flag.String("port", "7331", "TCP port to listen on")
	db := flag.String("db", "blue-bus.db", "Path to SQLite database file")
	flag.Parse()

	// BLUE_BUS_PORT env var acts as a fallback when --port is at its default.
	if *port == "7331" {
		if envPort := os.Getenv("BLUE_BUS_PORT"); envPort != "" {
			*port = envPort
		}
	}

	st, err := store.New(*db)
	if err != nil {
		log.Fatalf("blue-bus: open store: %v", err)
	}
	defer st.Close()

	sess := sessions.New()
	srv := bus.New(st, sess)

	mux := http.NewServeMux()
	mux.Handle("/mcp", srv.Handler())

	fmt.Fprintf(os.Stderr, "blue-bus listening on 127.0.0.1:%s\n", *port)
	if err := http.ListenAndServe("127.0.0.1:"+*port, mux); err != nil {
		log.Fatalf("blue-bus: listen: %v", err)
	}
}
