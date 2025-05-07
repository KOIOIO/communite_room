package main

import (
	"communicate_room/serve/internal/handler"
	"communicate_room/serve/internal/router"
	"fmt"
	"net/http"
)

func main() {
	go handler.StartHub()
	r := router.SetupRouter()
	if err := http.ListenAndServe("127.0.0.1:8080", r); err != nil {
		fmt.Println("server error:", err)
	}
}
