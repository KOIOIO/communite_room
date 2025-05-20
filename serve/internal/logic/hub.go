package logic

import (
	"communicate_room/serve/internal/model"
	"communicate_room/serve/internal/util"
	"encoding/json"
	"fmt"
	"sync"
)

type Hub struct {
	Clients    map[*model.Connection]bool
	Broadcast  chan []byte
	Register   chan *model.Connection
	Unregister chan *model.Connection
	mu         sync.Mutex // 用于保护 Clients 并发访问
}

var HubInstance = &Hub{
	Clients:    make(map[*model.Connection]bool),
	Broadcast:  make(chan []byte),
	Register:   make(chan *model.Connection),
	Unregister: make(chan *model.Connection),
}

var (
	UserList   = []string{}
	userListMu sync.Mutex // 用于保护 UserList 并发访问
)

func (h *Hub) Run() {
	for {
		select {
		case conn := <-h.Register:
			h.mu.Lock()
			h.Clients[conn] = true
			h.mu.Unlock()
			conn.Data.Ip = conn.Ws.RemoteAddr().String()
			conn.Data.Type = "handshake"
			userListMu.Lock()
			conn.Data.UserList = make([]string, len(UserList))
			copy(conn.Data.UserList, UserList)
			userListMu.Unlock()
			data, err := json.Marshal(conn.Data)
			if err != nil {
				fmt.Printf("JSON marshal error: %v\n", err)
				continue
			}
			conn.Sc <- data

		case conn := <-h.Unregister:
			h.mu.Lock()
			if _, ok := h.Clients[conn]; ok {
				delete(h.Clients, conn)
				close(conn.Sc)
			}
			h.mu.Unlock()

		case message := <-h.Broadcast:
			h.mu.Lock()
			for conn := range h.Clients {
				select {
				case conn.Sc <- message:
				default:
					delete(h.Clients, conn)
					close(conn.Sc)
				}
			}
			h.mu.Unlock()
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
		err = json.Unmarshal(message, &c.Data)
		if err != nil {
			fmt.Printf("JSON unmarshal error: %v\n", err)
			continue
		}
		switch c.Data.Type {
		case "login":
			c.Data.User = c.Data.Content
			c.Data.From = c.Data.User
			userListMu.Lock()
			UserList = append(UserList, c.Data.User)
			c.Data.UserList = make([]string, len(UserList))
			copy(c.Data.UserList, UserList)
			userListMu.Unlock()
			data, err := json.Marshal(c.Data)
			if err != nil {
				fmt.Printf("JSON marshal error: %v\n", err)
				continue
			}
			HubInstance.Broadcast <- data

		case "user":
			c.Data.Type = "user"
			data, err := json.Marshal(c.Data)
			if err != nil {
				fmt.Printf("JSON marshal error: %v\n", err)
				continue
			}
			HubInstance.Broadcast <- data

		case "logout":
			c.Data.Type = "logout"
			userListMu.Lock()
			UserList = util.Remove(UserList, c.Data.User)
			c.Data.UserList = make([]string, len(UserList))
			copy(c.Data.UserList, UserList)
			userListMu.Unlock()
			data, err := json.Marshal(c.Data)
			if err != nil {
				fmt.Printf("JSON marshal error: %v\n", err)
				continue
			}
			HubInstance.Broadcast <- data
			HubInstance.Unregister <- c

		default:
			fmt.Println("default case")
		}
	}
}

func writer(c *model.Connection) {
	for msg := range c.Sc {
		err := c.Ws.WriteMessage(1, msg)
		if err != nil {
			fmt.Printf("Write message error: %v\n", err)
			break
		}
	}
	err := c.Ws.Close()
	if err != nil {
		fmt.Printf("Close WebSocket error: %v\n", err)
	}
}
