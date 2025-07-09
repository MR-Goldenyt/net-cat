package main

import (
	"TCPChat/server"
	"TCPChat/utils"
	"fmt"
	"os"
)

func main() {
	port := utils.ParsePort()
	go utils.HandleGracefulExit()
	s := server.NewServer(port)
	go s.Start()

	<-utils.Done
	fmt.Println("Program exited cleanly.")
	os.Exit(0)
}
