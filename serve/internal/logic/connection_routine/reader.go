package connection_routine

import (
	"communicate_room/serve/internal/logic/Hub"
	"communicate_room/serve/internal/model"
	"communicate_room/serve/internal/util"
	"encoding/json"
	"fmt"
)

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
			Hub.UserListMu.Lock()
			// 去重：先移除已存在的同名用户，再追加最新的登录用户
			Hub.UserList = util.Remove(Hub.UserList, c.Data.User)
			Hub.UserList = append(Hub.UserList, c.Data.User)
			c.Data.UserList = make([]string, len(Hub.UserList))
			copy(c.Data.UserList, Hub.UserList)
			Hub.UserListMu.Unlock()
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
			Hub.UserListMu.Lock()
			Hub.UserList = util.Remove(Hub.UserList, c.Data.User)
			c.Data.UserList = make([]string, len(Hub.UserList))
			copy(c.Data.UserList, Hub.UserList)
			Hub.UserListMu.Unlock()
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
