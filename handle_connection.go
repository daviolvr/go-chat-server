package main

import (
	"bufio"
	"fmt"
	"net"
)

// Lê dados da conexão e imprime no terminal
func HandleConnection(conn net.Conn) {
	defer conn.Close()

	// Cria um leitor bufferizado da conexão
	reader := bufio.NewReader(conn)

	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Cliente desconectado:", conn.RemoteAddr())
			return
		}

		fmt.Printf("[%s] %s", conn.RemoteAddr(), message)
	}
}
