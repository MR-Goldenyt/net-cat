package server

import (
	"sync"

	"TCPChat/utils"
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
	if valid := utils.IsPrintableASCII(msg); !valid {
		return
	}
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

func isNameTaken(name string) bool {
	for _, client := range clients {
		if client.Name == name {
			return true
		}
	}
	return false
}
