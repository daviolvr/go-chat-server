package main

import (
	"net"
	"sync"
)

// Canal de mensagens entre clients
var messages = make(chan string)

// Mapa de conexões ativas
var clients = make(map[net.Conn]bool)

// Mutex para proteger acesso ao mapa
var mu sync.Mutex

// Goroutine para fazer broadcast das mensagens
func StartBroadcast() {
	for {
		msg := <-messages

		// Envia a mensagem para todos os clientes conectados
		mu.Lock()
		for conn := range clients {
			conn.Write([]byte(msg))
		}

		mu.Unlock()
	}
}
