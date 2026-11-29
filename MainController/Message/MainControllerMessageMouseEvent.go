package mcm

import (
	btn "github.com/vault-thirteen/Direct2D/MainController/button"
	c "github.com/vault-thirteen/Direct2D/common"
	"github.com/vault-thirteen/auxie/errors"
)

type MainControllerMessageMouseEvent struct {
	CursorX     int
	CursorY     int
	ButtonType  btn.MouseButtonType
	ButtonState btn.ButtonState
}

func NewMainControllerMessageMouseEvent(cx int, cy int, btnType btn.MouseButtonType, btnState btn.ButtonState) (me *MainControllerMessageMouseEvent, err error) {
	if btnType > btn.MouseButtonTypeMax {
		return nil, errors.ErrorFromText(c.Err_UnknownType)
	}
	if (btnState != btn.ButtonState_Pressed) && (btnState != btn.ButtonState_Released) {
		return nil, errors.ErrorFromText(c.Err_UnknownState)
	}

	me = &MainControllerMessageMouseEvent{
		CursorX:     cx,
		CursorY:     cy,
		ButtonType:  btnType,
		ButtonState: btnState,
	}

	return me, nil
}
