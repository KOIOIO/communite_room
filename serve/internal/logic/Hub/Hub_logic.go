package Hub

import (
	"encoding/json"
	"fmt"
)

// Instead of defining a method on Hub.Hub, create a standalone function
func RunHub(h *Hub) {
	for {
		select {
		case conn := <-h.Register:
			h.Mu.Lock()
			h.Clients[conn] = true
			h.Mu.Unlock()
			conn.Data.Ip = conn.Ws.RemoteAddr().String()
			conn.Data.Type = "handshake"
			UserListMu.Lock()
			conn.Data.UserList = make([]string, len(UserList))
			copy(conn.Data.UserList, UserList)
			UserListMu.Unlock()
			data, err := json.Marshal(conn.Data)
			if err != nil {
				fmt.Printf("JSON marshal error: %v\n", err)
				continue
			}
			conn.Sc <- data
		case conn := <-h.Unregister:
			h.Mu.Lock()
			if _, ok := h.Clients[conn]; ok {
				delete(h.Clients, conn)
				close(conn.Sc)
			}
			h.Mu.Unlock()
		case message := <-h.Broadcast:
			h.Mu.Lock()
			for conn := range h.Clients {
				select {
				case conn.Sc <- message:
				default:
					delete(h.Clients, conn)
					close(conn.Sc)
				}
			}
			h.Mu.Unlock()
		}
	}
}
