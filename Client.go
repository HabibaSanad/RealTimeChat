package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

func main() {
	conn, err := net.Dial("tcp", "127.0.0.1:1234")
	if err != nil {
		fmt.Println("Error connecting to server:", err)
		return
	}
	defer conn.Close()

	serverReader := bufio.NewReader(conn)
	fmt.Print(func() string {
		prompt, _ := serverReader.ReadString('\n')
		return prompt
	}())

	nameReader := bufio.NewReader(os.Stdin)
	name, _ := nameReader.ReadString('\n')
	name = strings.TrimSpace(name)
	fmt.Fprintln(conn, name)

	fmt.Println("\nWelcome,", name, "! Type your messages below. (type 'exit' to leave)\n")

	go func() {
		for {
			msg, err := serverReader.ReadString('\n')
			if err != nil {
				fmt.Println("Disconnected from server")
				os.Exit(0)
			}
			fmt.Print(msg)
		}
	}()

	for {
		fmt.Print("> ")
		text, _ := nameReader.ReadString('\n')
		text = strings.TrimSpace(text)
		if strings.ToLower(text) == "exit" {
			fmt.Println("Goodbye!")
			break
		}
		fmt.Fprintln(conn, text)
	}
}
