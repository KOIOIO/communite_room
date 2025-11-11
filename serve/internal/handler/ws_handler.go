package handler

import (
	"communicate_room/serve/internal/logic"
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
	logic.HubInstance.Register <- conn
	go logic.HandleConnection(conn)
}

func StartHub() {
	logic.HubInstance.Run()
}
