package connection_routine

import "communicate_room/serve/internal/model"

func HandleConnection(c *model.Connection) {
	go writer(c)
	reader(c)
}
