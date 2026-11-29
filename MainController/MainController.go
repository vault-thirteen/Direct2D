package mc

import (
	"image/color"
	"sync"

	"github.com/vault-thirteen/Direct2D/MainController/button"
	mcm "github.com/vault-thirteen/Direct2D/MainController/message"
	c "github.com/vault-thirteen/Direct2D/common"
	mcci "github.com/vault-thirteen/auxie/MCCI"
	stct "github.com/vault-thirteen/auxie/Start-Controller"
	"github.com/vault-thirteen/auxie/cio"
	"github.com/vault-thirteen/auxie/errors"
	"github.com/vault-thirteen/auxie/os/win32"
	b "github.com/vault-thirteen/auxie/os/win32/base"
	e "github.com/vault-thirteen/auxie/os/win32/enum"
)

const (
	Msg_MainControllerStart = "Main Controller Start"
	Msg_MainControllerStop  = "Main Controller Stop"
)

const (
	Err_NullPointer     = "null pointer"
	Err_ChannelIsClosed = "channel is closed"
)

type MainController struct {
	settings       *MainControllerSettings
	appHwnd        b.HWND
	sc             *stct.StartController
	messageChannel *chan *mcm.MainControllerMessage
	backChannel    *chan c.OsChanMsg
	hDataEvent     b.HANDLE
	workWg         *sync.WaitGroup
	mbdp           *btn.MouseButtonDownPos
	frameImage     *mcci.Image[uint8]
	frameImageLock *sync.Mutex
}

func NewMainController(settings *MainControllerSettings) (mc *MainController, err error) {
	if settings == nil {
		return nil, errors.ErrorFromText(Err_NullPointer)
	}

	err = settings.Validate()
	if err != nil {
		return nil, err
	}

	ch := make(chan *mcm.MainControllerMessage, settings.messageChannelSize)

	mc = &MainController{
		settings:       settings,
		sc:             stct.NewStartController(),
		messageChannel: &ch,
		backChannel:    settings.backChannel,
		hDataEvent:     settings.hDataEvent,
		workWg:         new(sync.WaitGroup),
		mbdp:           btn.NewMouseButtonDownPos(),
		frameImageLock: new(sync.Mutex),
	}

	var x any
	x, err = mcci.NewImageWithSizeAndColour(1, 1, color.RGBA{R: 0, G: 0, B: 0, A: 0}, mcci.PixelFormat_Integer_1B, mcci.AlphaChannelMode_Straight)
	if err != nil {
		return nil, err
	}

	var ok bool
	mc.frameImage, ok = x.(*mcci.Image[uint8])
	if !ok {
		return nil, errors.ErrorFromText(mcci.Err_UnsupportedChannelPixelFormat)
	}

	return mc, nil
}
func (mc *MainController) Start(appHwnd b.HWND) (err error) {
	err = mc.sc.BeginStart()
	if err != nil {
		return err
	}

	if appHwnd == 0 {
		return errors.ErrorFromFormattedText(Errf_ErrorInField, Field_AppHwnd)
	}
	mc.appHwnd = appHwnd

	mc.workWg.Add(1)
	go mc.runWorker()

	err = mc.sc.CompleteStart()
	if err != nil {
		return err
	}

	return nil
}
func (mc *MainController) Stop() (err error) {
	err = mc.sc.BeginStop()
	if err != nil {
		return err
	}

	if mc.messageChannel == nil {
		return errors.ErrorFromText(Err_NullPointer)
	}

	// Unfortunately, the architecture of Go language is so terrible, that you
	// can not safely check whether the channel was already closed or not.
	defer func() {
		x := recover()
		if x != nil {
			// Channel was already closed.
			err = c.RecoveryError(x, Err_ChannelIsClosed)
		}
	}()
	close(*mc.messageChannel)

	mc.workWg.Wait()

	err = mc.sc.CompleteStop()
	if err != nil {
		return err
	}

	return nil
}
func (mc *MainController) runWorker() {
	cio.PrintMessage(Msg_MainControllerStart)
	defer func() {
		mc.workWg.Done()
		cio.PrintMessage(Msg_MainControllerStop)
	}()

	for msg := range *mc.messageChannel {
		switch msg.Type {
		case mcm.MainControllerMessageType_MouseEvent:
			mc.processMouseEvent(msg)

		case mcm.MainControllerMessageType_KeyboardEvent:
			mc.processKeyboardEvent(msg)

		case mcm.MainControllerMessageType_ResizeEvent:
			mc.processResizeEvent(msg)

		case mcm.MainControllerMessageType_Quit:
			mc.processQuitEvent(msg)
		}
	}
}
func (mc *MainController) processMouseEvent(msg *mcm.MainControllerMessage) {
	if msg.MouseEvent.ButtonState == btn.ButtonState_Pressed {
		mc.mbdp.RegisterPressPosition(msg.MouseEvent.ButtonType, msg.MouseEvent.CursorX, msg.MouseEvent.CursorY)
	}
	if msg.MouseEvent.ButtonState == btn.ButtonState_Released {
		pressPos := mc.mbdp.GetPressPosition(msg.MouseEvent.ButtonType)
		if (pressPos != nil) && (pressPos.X == msg.MouseEvent.CursorX) && (pressPos.Y == msg.MouseEvent.CursorY) {
			if mc.settings.isDebug {
				cio.PrintMessage("Mouse Click, buttonType:", msg.MouseEvent.ButtonType)
			}
		}
		mc.mbdp.UnRegisterPressPosition(msg.MouseEvent.ButtonType)
	}

	if mc.settings.isDebug {
		cio.PrintMessage(msg.MouseEvent)
	}
}
func (mc *MainController) processKeyboardEvent(msg *mcm.MainControllerMessage) {
	if mc.settings.isDebug {
		if msg.KeyboardEvent.ButtonName != nil {
			cio.PrintMessage(msg.KeyboardEvent, *msg.KeyboardEvent.ButtonName)
		} else {
			cio.PrintMessage(msg.KeyboardEvent)
		}
	}
}
func (mc *MainController) processResizeEvent(msg *mcm.MainControllerMessage) {
	mc.frameImageLock.Lock()
	defer mc.frameImageLock.Unlock()

	width := mcci.Size(msg.ResizeEvent.Width)
	height := mcci.Size(msg.ResizeEvent.Height)

	mc.frameImage.Resize(width, height)

	var dstArea = mcci.NewAreaFromDimensions(width, height)
	err := mc.frameImage.FillWithColour(color.RGBA{R: 127, G: 127, B: 0, A: 255}, dstArea)
	if err != nil {
		errors.LogError(err)
		return
	}

	var frameBytes []byte
	frameBytes, err = mc.frameImage.ExportToDirect2D(e.DXGI_FORMAT_B8G8R8A8_UNORM, e.D2D1_ALPHA_MODE_PREMULTIPLIED)
	if err != nil {
		errors.LogError(err)
		return
	}

	msgToMain := c.NewOsChanMsg_Frame(frameBytes, width, height)

	err = mc.sendMessageToMainThread(msgToMain)
	if err != nil {
		errors.LogError(err)
		return
	}

	if mc.settings.isDebug {
		cio.PrintMessage(msg.ResizeEvent)
	}

	// Wait until main thread receives the message.
	msgToMain.WG.Wait()

	var ret b.BOOL
	ret = win32.InvalidateRect(mc.appHwnd, nil, 1)
	if ret == 0 {
		err = c.FunctionFailure("InvalidateRect")
		errors.LogError(err)
		return
	}
}
func (mc *MainController) processQuitEvent(msg *mcm.MainControllerMessage) {
	if mc.settings.isDebug {
		cio.PrintMessage(msg)
	}
}
func (mc *MainController) ReceiveMessage(msg *mcm.MainControllerMessage) (err error) {
	if !mc.sc.IsRunning() {
		return errors.ErrorFromText(stct.Err_NotRunning)
	}

	if mc.messageChannel == nil {
		return errors.ErrorFromText(Err_NullPointer)
	}

	// Unfortunately, the architecture of Go language is so terrible, that you
	// can not safely check whether the channel was closed or not.
	defer func() {
		x := recover()
		if x != nil {
			// Channel is closed.
			err = c.RecoveryError(x, Err_ChannelIsClosed)
		}
	}()
	*mc.messageChannel <- msg

	return nil
}
func (mc *MainController) sendMessageToMainThread(msg c.OsChanMsg) (err error) {
	*mc.backChannel <- msg

	_, err = win32.SetEvent(mc.hDataEvent)
	if err != nil {
		return err
	}

	return nil
}
