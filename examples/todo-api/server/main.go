// Command todo-api is a simple in-memory Todo REST API used to demonstrate
// reqx request files. It requires no external dependencies.
//
// # Endpoints
//
//	POST   /auth/login         Authenticate; returns a bearer token
//	POST   /auth/logout        Invalidate the caller's token
//	GET    /todos              List todos owned by the caller
//	POST   /todos              Create a todo
//	GET    /todos/{id}         Get a single todo
//	PATCH  /todos/{id}         Update title and/or completed flag
//	DELETE /todos/{id}         Delete a todo
//
// # Pre-seeded accounts
//
//	alice / password123
//	bob   / secret
//
// # Usage
//
//	go run . [-addr :8080]
package main

import (
	"flag"
	"log"
	"net/http"
)

func main() {
	addr := flag.String("addr", ":8080", "TCP address to listen on")
	flag.Parse()

	srv := newServer()
	log.Printf("todo-api listening on %s", *addr)
	log.Printf("pre-seeded accounts: alice/password123  bob/secret")
	if err := http.ListenAndServe(*addr, srv.routes()); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
