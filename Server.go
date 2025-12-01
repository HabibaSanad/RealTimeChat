package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
)

type Client struct {
	Name string
	Conn net.Conn
}

// Global variables
var (
	clients  = make(map[net.Conn]string)
	mu       sync.Mutex
	messages = make(chan string)
)

func main() {
	listener, err := net.Listen("tcp", ":1234")
	if err != nil {
		fmt.Println("Error starting server:", err)
		return
	}
	defer listener.Close()

	fmt.Println("Server listening on :1234")

	go broadcaster()

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Connection error:", err)
			continue
		}
		go handleClient(conn)
	}
}

func broadcaster() {
	for {
		msg := <-messages
		mu.Lock()
		for conn := range clients {
			senderName := clients[conn]
			if !startsWith(msg, senderName+":") && !startsWith(msg, "System: User "+senderName+" joined") && !startsWith(msg, "System: User "+senderName+" left") {
				fmt.Fprintln(conn, msg)
			}
		}
		mu.Unlock()
	}
}

func handleClient(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)

	_, _ = conn.Write([]byte("Enter your name:\n"))
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	mu.Lock()
	clients[conn] = name
	mu.Unlock()

	messages <- "System: User " + name + " joined"

	for {
		text, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}
		messages <- name + ": " + text
	}

	mu.Lock()
	delete(clients, conn)
	mu.Unlock()
	messages <- "System: User " + name + " left"
}

func startsWith(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}
