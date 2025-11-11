package main

import (
    "communicate_room/serve/internal/handler"
    "communicate_room/serve/internal/router"
)

func main() {
    go handler.StartHub()
    r := router.InitRouter()
    if err := r.Run("127.0.0.1:8080"); err != nil {
        panic(err)
    }
}
