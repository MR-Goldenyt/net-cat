# 💬 NET-CAT

## ✨ Description

This project involves recreating NetCat using a server-client architecture where the program can run in server mode, listening on a specified port for incoming connections with a maximum of 10 clients, or in client mode, connecting to a specified port to send information to the server.

## 🚀 Quick Start

````bash
# Clone your project
```bash
git clone https://learn.reboot01.com/git/ymuhamma/net-cat.git
cd net-cat

# Get dependencies & launch the server
go mod tidy
go run main.go
````

Get ready to dive into the heart of the TCP chat where connections come alive and messages flow with magic.

## 🛠️ Features

* **Multi-Client TCP Connection**: Supports up to 10 simultaneous client connections.
* **Message Broadcasting**: Messages are sent to all connected clients.
* **Timestamped Messages**: Each message includes the time it was sent and the sender’s name.
* **Message History**: New clients receive all previous chat messages when they join.
* **Join/Leave Notifications**: All clients are notified when someone joins or leaves the chat.
* **Empty Message Filter**: Empty messages from clients are not broadcasted.
* **Stable Connections:** Client disconnections do not affect other connected clients.
* **Error Handling:** Handles errors gracefully on both server and client sides.

## 📂 Project Structure

```plaintext
tcpchat/
├── main.go         🖥️    CLI and program entry point
├── server/         🌐    TCP server setup, client management, chat handling
│   ├── server.go          🔧    TCP server setup
│   ├── client.go          🔧    Client struct and handlers
│   └── chat.go            🔧    Message handling and broadcasting
├── utils/          🔧    ASCII art, timestamp formatting, usage error helpers
│   └── utils.go           📄    Utility functions
├── logs/           📁    Persistent chat logs (optional)
│   └── chat.log           📄    Log file
├── go.mod          📦    Go module definition file
└── README.md       📘    Project documentation and usage guide

```

## ✍️ Authors

* **Yousif Muhammad**
* **Hasan Alahmed**
* **Shaikha Alkaabi**

---

Start Chatting!