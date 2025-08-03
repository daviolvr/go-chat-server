package main

import (
	"fmt"
	"net"
)

func main() {
	// Tenta escutar por conexões TCP na porta 8080
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		fmt.Println("Erro ao iniciar o servidor:", err)
		return
	}

	defer listener.Close()

	fmt.Println("Servidor escutando na porta 8080...")

	go StartBroadcast()

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Erro ao aceitar conexão:", err)
			continue
		}

		// Quando o cliente se conectar, é impresso o indereço dele
		fmt.Println("Novo cliente conectado:", conn.RemoteAddr())

		// Lida com o cliente em uma função separada usando goroutines
		go HandleConnection(conn)
	}
}
