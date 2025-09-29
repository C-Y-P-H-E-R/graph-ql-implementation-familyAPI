package main

import (
	"github.com/gorilla/websocket"
)

type client struct {
	// the websocket connection
	socket *websocket.Conn
	// room - where all clients are connected
	room *room
	// a channel to receive messages from clients
	recieve chan []byte
}

func (c *client) read() {
	defer c.socket.Close()
	for {
		_, msg, err := c.socket.ReadMessage()
		if err != nil {
			break
		}
		c.room.forward <- msg
	}
}

func (c *client) write() {
	defer c.socket.Close()
	for msg := range c.recieve {
		err := c.socket.WriteMessage(websocket.TextMessage, msg)
		if err != nil {
			break
		}
	}
}
