package handler

import (
	"communicate_room/serve/internal/logic/Hub"
	"communicate_room/serve/internal/logic/connection_routine"
	"communicate_room/serve/internal/model"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = &websocket.Upgrader{
	ReadBufferSize:  512,
	WriteBufferSize: 512,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

func WsHandler(c *gin.Context) {
	ws, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	conn := &model.Connection{
		Ws:   ws,
		Sc:   make(chan []byte, 256),
		Data: &model.Data{},
	}
	connection_routine.HubInstance.Register <- conn
	go connection_routine.HandleConnection(conn)
}

func StartHub() {
	Hub.RunHub(connection_routine.HubInstance)
}
