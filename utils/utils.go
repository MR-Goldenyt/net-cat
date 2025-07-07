package utils

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"sync"
	"time"
)

var (
	logFile  *os.File
	logOnce  sync.Once
	logMutex sync.Mutex
)

const DEFAULT_PORT = "8989"

func ParsePort() string {
	if len(os.Args) == 1 {
		return DEFAULT_PORT
	}

	_, err := strconv.Atoi(os.Args[1])

	if len(os.Args) != 2 || err != nil {
		fmt.Println("[USAGE]: ./TCPChat $port")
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

func LogMessage(message string) {
	logOnce.Do(func() {
		var err error
		logFile, err = os.OpenFile("logs/chat.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			log.Fatalf("Failed to open log file: %v", err)
		}
	})

	logMutex.Lock()
	defer logMutex.Unlock()

	logFile.WriteString(message + "\n")
}

func IsPrintableASCII(s string) bool {
	for _, r := range s {
		if r < 32 || r > 126 {
			return false
		}
	}
	return true
}
