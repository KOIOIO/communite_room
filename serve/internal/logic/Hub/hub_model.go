package Hub

import (
	"communicate_room/serve/internal/model"
	"sync"
)

type Hub struct {
	Clients    map[*model.Connection]bool
	Broadcast  chan []byte
	Register   chan *model.Connection
	Unregister chan *model.Connection
	Mu         sync.Mutex // 用于保护 Clients 并发访问
}

var (
	UserList   = []string{}
	UserListMu sync.Mutex // 用于保护 UserList 并发访问
)
