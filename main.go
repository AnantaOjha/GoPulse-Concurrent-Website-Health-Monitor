package main

import (
	"log"
	"net/http"

	"gopulse/handlers"
	"gopulse/services"
)

func main() {
	// One client is shared by every check. Deadlines come from the request context
	// and from Monitor.Timeout, so this client has no Client.Timeout of its own.
	monitor := services.NewMonitor(services.NewChecker(&http.Client{}))
	addr := ":8080"
	log.Printf("gopulse listening on %s", addr)
	if err := http.ListenAndServe(addr, handlers.Routes(monitor)); err != nil {
		log.Fatal(err)
	}
}
