package app

import (
	"yljd/internal/noqM"
)

func toplat(data interface{}) {

	noqM.PubMsg(noqM.PLATFORM_SEND, data)
}
