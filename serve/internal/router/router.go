package router

import (
	"communicate_room/serve/internal/handler"
	"github.com/gorilla/mux"
)

func SetupRouter() *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/ws", handler.WsHandler)
	return r
}
