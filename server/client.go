package server

import (
	"bufio"
	"fmt"
	"net"
	"strings"

	"TCPChat/utils"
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
	name := ""

	for {
		conn.Write([]byte("[ENTER YOUR NAME]: "))
		rawName, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		name = strings.TrimSpace(rawName)

		clientsLock.Lock()

		if name == "" || name == "console" {
			conn.Write([]byte("Invalid name. Try again.\n"))
			clientsLock.Unlock()
			continue
		}

		if len(clients) >= MAX_CLIENTS {
			conn.Write([]byte("Server is full. Try again later.\n"))
			clientsLock.Unlock()
			return
		}

		if isNameTaken(name) {
			conn.Write([]byte("This name is already in use. Try again.\n"))
			clientsLock.Unlock()
			continue
		}
		clientsLock.Unlock()
		break
	}

	client := &Client{Name: name, Conn: conn, Ch: make(chan string)}

	clientsLock.Lock()
	clients[conn] = client
	clientsLock.Unlock()

	go writeToClient(client)

	sendHistory(client)
	joinMsg := utils.FormatMessage("console",fmt.Sprintf("%s has joined our chat...", client.Name))
	addToHistory(joinMsg)
	broadcast(joinMsg)	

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

	leaveMsg := utils.FormatMessage("console",fmt.Sprintf("%s has left our chat...", client.Name))
	addToHistory(leaveMsg)
	broadcast(leaveMsg)
}

func writeToClient(client *Client) {
	for msg := range client.Ch {
		_, err := client.Conn.Write([]byte(msg + "\n"))
		if err != nil {
			return
		}
	}
}
