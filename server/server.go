package server

import (
	"fmt"
	"net"
)

type Server struct {
	Port string
}

func NewServer(port string) *Server {
	return &Server{Port: port}
}

func (s *Server) Start() {
	listener, err := net.Listen("tcp", ":"+s.Port)
	if err != nil {
		fmt.Println("[ERROR] Unable to listen on port:", err)
		return
	}
	defer listener.Close()
	fmt.Println("Listening on the port:", s.Port)

	go broadcaster()

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("[ERROR] Failed to accept connection:", err)
			continue
		}

		clientsLock.Lock()
		if len(clients) >= MAX_CLIENTS {
			clientsLock.Unlock()
			conn.Write([]byte("Server is full. Try again later.\n"))
			conn.Close()
			continue
		}
		clientsLock.Unlock()

		go handleClient(conn)
	}
}
