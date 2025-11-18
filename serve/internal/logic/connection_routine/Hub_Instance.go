package connection_routine

import (
	"communicate_room/serve/internal/logic/Hub"
	"communicate_room/serve/internal/model"
)

var HubInstance = &Hub.Hub{
	Clients:    make(map[*model.Connection]bool),
	Broadcast:  make(chan []byte),
	Register:   make(chan *model.Connection),
	Unregister: make(chan *model.Connection),
}
