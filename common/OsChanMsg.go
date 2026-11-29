package c

import "sync"

// OsChanMsg is a message sent from the main controller.
type OsChanMsg struct {
	Type  OsChanMsgType
	Frame []byte
	WG    *sync.WaitGroup
}

func NewOsChanMsg_Frame(frame []byte) (msg OsChanMsg) {
	msg = OsChanMsg{
		Type:  OsChanMsgType_Frame,
		Frame: frame,
		WG:    new(sync.WaitGroup),
	}

	msg.WG.Add(1)

	return msg
}
