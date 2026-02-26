package utils

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"

	"github.com/gorilla/websocket"
)

func Client(port int) {
	// Change this URL to match your server's address/port
	wsURL := fmt.Sprintf("ws://localhost:%d/ws", port) // or wss:// for TLS

	// Connect to the WebSocket server
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		log.Fatalf("Failed to connect to %s: %v", wsURL, err)
	}
	defer conn.Close()

	fmt.Println("Connected to WebSocket server at", wsURL)
	fmt.Println("Type messages and press Enter to send. Type 'exit' or Ctrl+C to quit.")

	// Handle graceful shutdown (Ctrl+C)
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Wait group to keep main running until done
	var wg sync.WaitGroup
	wg.Add(2)

	// Goroutine 1: Read incoming messages from server
	go func() {
		defer wg.Done()
		for {
			_, message, err := conn.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					log.Printf("Server closed connection unexpectedly: %v", err)
				}
				return
			}
			fmt.Printf("\n[SERVER] %s\n", string(message))
			fmt.Print("> ") // prompt again
		}
	}()

	// Goroutine 2: Read from stdin and send messages
	go func() {
		defer wg.Done()
		scanner := bufio.NewScanner(os.Stdin)

		for scanner.Scan() {
			text := strings.TrimSpace(scanner.Text())
			if text == "" {
				continue
			}
			if text == "exit" || text == "quit" {
				fmt.Println("Exiting...")
				conn.Close()
				return
			}

			err := conn.WriteMessage(websocket.TextMessage, []byte(text))
			if err != nil {
				log.Printf("Failed to send message: %v", err)
				return
			}
			fmt.Printf("[YOU] %s\n", text)
		}

		if err := scanner.Err(); err != nil {
			log.Printf("Error reading input: %v", err)
		}
	}()

	// Wait for shutdown signal or client exit
	go func() {
		<-sigChan
		fmt.Println("\nReceived shutdown signal. Closing connection...")
		conn.Close()
	}()

	wg.Wait()
	fmt.Println("Client closed.")
}