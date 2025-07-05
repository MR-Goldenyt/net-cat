package server

import (
	"TCPChat/utils"
	"sync"
)

const MAX_CLIENTS = 10

var (
	clients     = make(map[interface{}]*Client)
	clientsLock sync.Mutex
	broadcastCh = make(chan string)
	messageLog  []string
)

func broadcaster() {
	for msg := range broadcastCh {
		clientsLock.Lock()
		for _, client := range clients {
			select {
			case client.Ch <- msg:
			default:
			}
		}
		clientsLock.Unlock()
	}
}

func broadcast(msg string) {
	broadcastCh <- msg

	utils.LogMessage(msg)
}

func sendHistory(client *Client) {
	for _, msg := range messageLog {
		client.Ch <- msg
	}
}

func addToHistory(msg string) {
	messageLog = append(messageLog, msg)
}
