package server

import (
	"TCPChat/utils"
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
	utils.CreateLogFile()

	go broadcaster()

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("[ERROR] Failed to accept connection:", err)
			continue
		}

		go handleClient(conn)
	}
}

func GetOutboundIP() string {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "unknown"
	}
	defer conn.Close()

	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP.String()
}
