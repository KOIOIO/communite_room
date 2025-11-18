package connection_routine

import (
	"communicate_room/serve/internal/model"
	"fmt"
)

func writer(c *model.Connection) {
	for msg := range c.Sc {
		err := c.Ws.WriteMessage(1, msg)
		if err != nil {
			fmt.Printf("Write message error: %v\n", err)
			break
		}
	}
	err := c.Ws.Close()
	if err != nil {
		fmt.Printf("Close WebSocket error: %v\n", err)
	}
}
