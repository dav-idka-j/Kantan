package main

import (
	"log"

	server "nihas101.de/kantan/internal/server"
)

func main() {
	// TODO: Do the stuff
	log.Print("Hello World!")
	// Spin up the server with configs, plugins repository, and the active hub
	config := server.LoadFromEnvFile()
	s := server.NewServer(config)
	s.Start() // Does not return
}
