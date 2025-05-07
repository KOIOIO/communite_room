package handler

import (
	"communicate_room/serve/internal/logic"
	"communicate_room/serve/internal/model"
	"github.com/gorilla/websocket"
	"net/http"
)

var upgrader = &websocket.Upgrader{
	ReadBufferSize:  512,
	WriteBufferSize: 512,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

func WsHandler(w http.ResponseWriter, r *http.Request) {
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	conn := &model.Connection{
		Ws:   ws,
		Sc:   make(chan []byte, 256),
		Data: &model.Data{},
	}
	logic.HubInstance.Register <- conn
	go logic.HandleConnection(conn)
}

func StartHub() {
	logic.HubInstance.Run()
}
