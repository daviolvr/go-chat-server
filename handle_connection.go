package main

import (
	"bufio"
	"fmt"
	"net"
)

// Lê dados da conexão e imprime no terminal
func HandleConnection(conn net.Conn) {
	defer conn.Close()

	// Adiciona o cliente ao mapa
	mu.Lock()
	clients[conn] = true
	mu.Unlock()

	// Cria um leitor bufferizado da conexão
	reader := bufio.NewReader(conn)

	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Cliente desconectado:", conn.RemoteAddr())

			// Remove o cliente do mapa
			mu.Lock()
			delete(clients, conn)
			mu.Unlock()

			return
		}

		// Monta a mensagem com IP do cliente
		finalMessage := fmt.Sprintf("[%s] %s", conn.RemoteAddr(), message)

		// Envia para o canal (broadcast)
		messages <- finalMessage
	}
}
