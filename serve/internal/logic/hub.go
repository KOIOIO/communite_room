package logic

import (
	"communicate_room/serve/internal/model"
	"communicate_room/serve/internal/util"
	"encoding/json"
	"fmt"
)

type Hub struct {
	Clients    map[*model.Connection]bool
	Broadcast  chan []byte
	Register   chan *model.Connection
	Unregister chan *model.Connection
}

var HubInstance = &Hub{
	Clients:    make(map[*model.Connection]bool),
	Broadcast:  make(chan []byte),
	Register:   make(chan *model.Connection),
	Unregister: make(chan *model.Connection),
}

var UserList = []string{}

func (h *Hub) Run() {
	for {
		select {
		case conn := <-h.Register:
			h.Clients[conn] = true
			conn.Data.Ip = conn.Ws.RemoteAddr().String()
			conn.Data.Type = "handshake"
			conn.Data.UserList = UserList
			data, _ := json.Marshal(conn.Data)
			conn.Sc <- data

		case conn := <-h.Unregister:
			if _, ok := h.Clients[conn]; ok {
				delete(h.Clients, conn)
				close(conn.Sc)
			}

		case message := <-h.Broadcast:
			for conn := range h.Clients {
				select {
				case conn.Sc <- message:
				default:
					delete(h.Clients, conn)
					close(conn.Sc)
				}
			}
		}
	}
}

func HandleConnection(c *model.Connection) {
	go writer(c)
	reader(c)
}

func reader(c *model.Connection) {
	for {
		_, message, err := c.Ws.ReadMessage()
		if err != nil {
			HubInstance.Unregister <- c
			break
		}
		json.Unmarshal(message, &c.Data)
		switch c.Data.Type {
		case "login":
			c.Data.User = c.Data.Content
			c.Data.From = c.Data.User
			UserList = append(UserList, c.Data.User)
			c.Data.UserList = UserList
			data, _ := json.Marshal(c.Data)
			HubInstance.Broadcast <- data

		case "user":
			c.Data.Type = "user"
			data, _ := json.Marshal(c.Data)
			HubInstance.Broadcast <- data

		case "logout":
			c.Data.Type = "logout"
			UserList = util.Remove(UserList, c.Data.User)
			data, _ := json.Marshal(c.Data)
			HubInstance.Broadcast <- data
			HubInstance.Unregister <- c

		default:
			fmt.Println("default case")
		}
	}
}

func writer(c *model.Connection) {
	for msg := range c.Sc {
		c.Ws.WriteMessage(1, msg)
	}
	c.Ws.Close()
}
