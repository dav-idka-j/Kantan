package main

import (
	server "davidkaj.de/kantan/internal/server"
)

func main() {
	config := server.LoadFromEnvFile()
	s := server.NewServer(config)
	s.Start() // Does not return
}
