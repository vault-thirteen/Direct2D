package mcm

import b "github.com/vault-thirteen/auxie/os/win32/base"

type MainControllerMessageResizeEvent struct {
	Width  b.UINT32
	Height b.UINT32
}

func NewMainControllerMessageResizeEvent(width, height b.UINT32) (re *MainControllerMessageResizeEvent) {
	re = &MainControllerMessageResizeEvent{
		Width:  width,
		Height: height,
	}

	return re
}
