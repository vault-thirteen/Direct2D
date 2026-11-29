package mcm

import (
	btn "github.com/vault-thirteen/Direct2D/MainController/button"
	c "github.com/vault-thirteen/Direct2D/common"
	"github.com/vault-thirteen/auxie/cio"
	"github.com/vault-thirteen/auxie/errors"
)

type MainControllerMessageKeyboardEvent struct {
	KeyCode     cio.KeyCode
	ButtonState btn.ButtonState
	ButtonName  *string
}

func NewMainControllerMessageKeyboardEvent(btnCode cio.KeyCode, btnState btn.ButtonState) (ke *MainControllerMessageKeyboardEvent, err error) {
	if (btnState != btn.ButtonState_Pressed) && (btnState != btn.ButtonState_Released) {
		return nil, errors.ErrorFromText(c.Err_UnknownState)
	}

	ke = &MainControllerMessageKeyboardEvent{
		KeyCode:     btnCode,
		ButtonState: btnState,
		ButtonName:  nil,
	}

	return ke, nil
}
