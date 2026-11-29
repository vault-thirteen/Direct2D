package c

import (
	"sync"

	mcci "github.com/vault-thirteen/auxie/MCCI"
)

// OsChanMsg is a message sent from the main controller.
type OsChanMsg struct {
	Type   OsChanMsgType
	Frame  []byte
	Width  mcci.Size
	Height mcci.Size
	WG     *sync.WaitGroup
}

func NewOsChanMsg_Frame(frame []byte, width mcci.Size, height mcci.Size) (msg OsChanMsg) {
	msg = OsChanMsg{
		Type:   OsChanMsgType_Frame,
		Frame:  frame,
		Width:  width,
		Height: height,
		WG:     new(sync.WaitGroup),
	}

	msg.WG.Add(1)

	return msg
}
