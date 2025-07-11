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

		if len(clients) >= MAX_CLIENTS {
			conn.Write([]byte("Server is full. Try again later.\n"))
			clientsLock.Unlock()
			return
		}

		if name == "console" || !utils.IsPrintableASCII(name) || (len(strings.ReplaceAll(name, " ", "")) < 1 || len(strings.ReplaceAll(name, " ", "")) > 14) {
			conn.Write([]byte("Invalid name. Name must be 1 to 14 characters long and contain only printable ASCII characters.\n"))
			clientsLock.Unlock()
			continue
		}

		if isNameTaken(name) {
			conn.Write([]byte("This name is already in use. Try again.\n"))
			clientsLock.Unlock()
			continue
		}

		if strings.Contains(name, " ") {
			name = utils.FormatName(name)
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
	joinMsg := utils.FormatMessage("console", fmt.Sprintf("%s has joined our chat...", client.Name))
	addToHistory(joinMsg)
	broadcast(joinMsg, client)

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		msg := scanner.Text()
		if strings.TrimSpace(msg) == "" {
			continue
		}
		if msg == "/help" {
			client.Ch <- utils.HelpMessage()
			continue
		} else if msg == "/ip" {
			client.Ch <- "---------------------------\n" +
				"Server IP: " + GetOutboundIP() +
				"\n---------------------------\n"
			continue
		} else if msg == "/clear" {
			client.Ch <- "\033[2J\033[H"
			continue
		} else if msg == "/exit" {
			disconnectClient(client)
			continue
		}
		msg = strings.TrimSpace(msg) // remove this if you dont want to trimspace messages
		formatted := utils.FormatMessage(client.Name, msg)
		addToHistory(formatted)
		broadcast(formatted, nil)
	}

	clientsLock.Lock()
	delete(clients, conn)
	close(client.Ch)
	clientsLock.Unlock()

	leaveMsg := utils.FormatMessage("console", fmt.Sprintf("%s has left our chat...", client.Name))
	addToHistory(leaveMsg)
	broadcast(leaveMsg, nil)
}

func writeToClient(client *Client) {
	for msg := range client.Ch {
		_, err := client.Conn.Write([]byte(msg + "\n"))
		if err != nil {
			return
		}
	}
}

func disconnectClient(client *Client) {
	clientsLock.Lock()
	defer clientsLock.Unlock()

	client.Conn.Close() // force disconnect
	delete(clients, client.Conn)
}
