package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"
)

func main() {
	listener, err := net.Listen("tcp", ":9000")

	if err != nil {
		fmt.Println("Server error:", err)
		return
	}

	defer listener.Close()

	fmt.Println("TCP server started on port 9000")

	for {
		conn, err := listener.Accept()

		if err != nil {
			fmt.Println("Connection error:", err)
			continue
		}

		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	fmt.Println("Client connected:", conn.RemoteAddr())

	reader := bufio.NewReader(conn)

	for {
		message, err := reader.ReadString('\n')

		if err != nil {
			return
		}

		message = strings.TrimSpace(message)

		switch {
		case strings.HasPrefix(message, "ECHO "):
			fmt.Fprintln(conn, "[ECHO]:", message[5:])

		case message == "TIME":
			fmt.Fprintln(conn, "[TIME]:", time.Now().Format(time.RFC3339))

		case message == "CLOSE" || message == "QUIT":
			fmt.Fprintln(conn, "Goodbye!")
			return

		default:
			fmt.Fprintln(conn, "Unknown command. Available: ECHO, TIME, CLOSE, QUIT")
		}
	}
}
