package server

import (
	"sync"

	"TCPChat/utils"
)

type BroadcastMessage struct {
	Msg     string
	Exclude *Client
}

const MAX_CLIENTS = 10

var (
	clients     = make(map[interface{}]*Client)
	clientsLock sync.Mutex
	broadcastCh = make(chan BroadcastMessage)
	messageLog  []string
)

func broadcaster() {
	for bmsg := range broadcastCh {
		clientsLock.Lock()
		for _, client := range clients {
			if client != bmsg.Exclude {
				select {
				case client.Ch <- bmsg.Msg:
				default:
				}
			}

		}
		clientsLock.Unlock()
	}
}

func broadcast(msg string, exclude *Client) {
	if valid := utils.IsPrintableASCII(msg); !valid {
		return
	}
	broadcastCh <- BroadcastMessage{Msg: msg, Exclude: exclude}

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
