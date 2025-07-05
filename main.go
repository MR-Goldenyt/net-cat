package main

import (
	"TCPChat/server"
	"TCPChat/utils"
)

func main() {
	port := utils.ParsePort() // Parse the port from args or default

	s := server.NewServer(port) // Create a new Server instance
	s.Start()                   // Start listening and handling clients
}
