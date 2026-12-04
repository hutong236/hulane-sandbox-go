package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:4112"
	}
	server := &http.Server{Addr: addr, Handler: NewMux(NewStore())}
	log.Fatal(server.ListenAndServe())
}
