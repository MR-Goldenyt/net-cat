package utils

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

var (
	logFile  *os.File
	logMutex sync.Mutex
	Done     = make(chan bool, 1)
)

const DEFAULT_PORT = "8989"

func ParsePort() string {
	if len(os.Args) == 1 {
		return DEFAULT_PORT
	}

	n, err := strconv.Atoi(os.Args[1])

	if len(os.Args) != 2 || err != nil {
		fmt.Println("[USAGE]: ./TCPChat $port")
		os.Exit(1)
	}

	if n < 1024 || n > 65535 {
		fmt.Printf("invalid port: %v. Port must be a number between 1024 and 65535\n", n)
		os.Exit(1)
	}

	return os.Args[1]
}

func GetWelcomeMessage() string {
	return "Welcome to TCP-Chat!\n" +
		"         _nnnn_\n" +
		"        dGGGGMMb\n" +
		"       @p~qp~~qMb\n" +
		"       M|@||@) M|\n" +
		"       @,----.JM|\n" +
		"      JS^\\__/  qKL\n" +
		"     dZP        qKRb\n" +
		"    dZP          qKKb\n" +
		"   fZP            SMMb\n" +
		"   HZM            MMMM\n" +
		"   FqM            MMMM\n" +
		" __| \".        |\\dS\"qML\n" +
		" |    `.       | `' \\Zq\n" +
		"_)      \\.___.,|     .'\n" +
		"\\____   )MMMMMP|   .'\n" +
		"     `-'       `--'\n"
}

func FormatMessage(name, msg string) string {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	return fmt.Sprintf("[%s][%s]:%s", timestamp, name, msg)
}

func IsPrintableASCII(s string) bool {
	for _, r := range s {
		if r < 32 || r > 126 {
			return false
		}
	}
	return true
}

func FormatName(name string) string {
	var result []rune
	spaceSeen := false

	for _, r := range name {
		if r == ' ' {
			if !spaceSeen {
				result = append(result, ' ')
				spaceSeen = true
			}
		} else {
			result = append(result, r)
			spaceSeen = false
		}
	}

	return strings.ReplaceAll(string(result), " ", "_")
}

func CreateLogFile() {
	timestamp := time.Now().Format("2006-01-02_15-04-05")
	filename := "./logs/" + timestamp + ".log"

	err := os.MkdirAll("./logs", 0755)
	if err != nil {
		log.Fatalf("Failed to create logs directory: %v", err)
	}

	logFile, err = os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Fatalf("Failed to open log file: %v", err)
	}

	LogMessage(FormatMessage("console", "Server started"))
}

func LogMessage(message string) {
	logMutex.Lock()
	defer logMutex.Unlock()

	if logFile == nil {
		return
	}

	_, err := logFile.WriteString(message + "\n")
	if err != nil {
		fmt.Printf("failed to write to log file: %v\n", err)
		return
	}
	logFile.Sync()
}

func CloseLogFile() {
	logMutex.Lock()
	defer logMutex.Unlock()

	if logFile != nil {
		logFile.Close()
		logFile = nil
	}
}

func HelpMessage() string {
	return "--------------------------------------------------------\n" +
		"/help       - Show this help message\n" +
		"/ip         - Display the server's IP address\n" +
		"/clear      - Clear the chat window (client-side only)\n" +
		"/exit       - Disconnect from the server\n" +
		"--------------------------------------------------------\n"
}

func HandleGracefulExit() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	sig := <-sigChan
	fmt.Printf("\nCaught signal: %v. Shutting down gracefully...\n", sig)

	LogMessage(FormatMessage("console", "Server shutting down"))
	CloseLogFile()

	Done <- true
}
