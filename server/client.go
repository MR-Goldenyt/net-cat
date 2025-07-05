package server

import (
	"bufio"
	"fmt"
	"net"
	"TCPChat/utils"
	"strings"
)

type Client struct {
	Name string
	Conn net.Conn
	Ch   chan string
}

func handleClient(conn net.Conn) {
	defer conn.Close()

	conn.Write([]byte(utils.GetWelcomeMessage()))

	reader := bufio.NewReader(conn)
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	if name == "" {
		conn.Write([]byte("Invalid name. Connection closed.\n"))
		return
	}

	client := &Client{Name: name, Conn: conn, Ch: make(chan string)}

	clientsLock.Lock()
	clients[conn] = client
	clientsLock.Unlock()

	go writeToClient(client)

	broadcast(fmt.Sprintf("%s has joined our chat...", client.Name))
	sendHistory(client)

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		msg := scanner.Text()
		if strings.TrimSpace(msg) == "" {
			continue
		}
		formatted := utils.FormatMessage(client.Name, msg)
		addToHistory(formatted)
		broadcast(formatted)
	}

	clientsLock.Lock()
	delete(clients, conn)
	close(client.Ch)
	clientsLock.Unlock()

	broadcast(fmt.Sprintf("%s has left our chat...", client.Name))
}

func writeToClient(client *Client) {
	for msg := range client.Ch {
		_, err := client.Conn.Write([]byte(msg + "\n"))
		if err != nil {
			return
		}
	}
}
