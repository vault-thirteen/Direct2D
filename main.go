package main

import (
	"unsafe"

	a "github.com/vault-thirteen/Direct2D/App"
	as "github.com/vault-thirteen/Direct2D/AppSettings"
	b "github.com/vault-thirteen/auxie/os/win32/base"
	e "github.com/vault-thirteen/auxie/os/win32/enum"
	"golang.org/x/sys/windows"
)

// This variable is a module marker, used for Windows API.
var mm byte = 255

func main() {
	appSettings := &as.AppSettings{
		Debug: as.AppDebugSettings{
			IsEnabled:              true,
			UseDirect2dDebug:       false,
			ShowOsMessages:         false,
			ShowWindowSizeOnResize: true,
			ShowMouseCoordinates:   true,
		},
		LockThread: true,
		Window: as.AppWindowSettings{
			Name:   "Window for tests with Direct2D API",
			Width:  640,
			Height: 480,
		},
		PrintJobsChannelSize:             1024, // See notes below.
		MainControllerMessageChannelSize: 1024, // See notes below.
		BackChannelSize:                  1024, // See notes below.
		ImagesToLoad: []string{
			`img\Row_of_Town_Houses.jpg`,
		},
		UseHardwareRendering:                     false,
		UseStraightAlphaChannelForImportedImages: false,
		RenderTargetFormat: as.AppRenderTargetFormatSettings{
			PixelFormat: e.DXGI_FORMAT_B8G8R8A8_UNORM,
			AlphaMode:   e.D2D1_ALPHA_MODE_PREMULTIPLIED,
		},
		BitmapFormat: as.AppBitmapFormatSettings{
			PixelFormat: e.DXGI_FORMAT_B8G8R8A8_UNORM,
			AlphaMode:   e.D2D1_ALPHA_MODE_PREMULTIPLIED,
		},
	}

	/*

		Notes.

		Unfortunately, architecture of Windows O.S. in incompatible with
		concurrency model of Go programming language.

		Even if you use 'MsgWaitForMultipleObjectsEx' function to simulate
		concurrent reading of message from Windows operating system and
		reading of messages from Go channels, architecture of Windows O.S.
		does not allow you to read these messages truly asynchronously.

		Documentation suggests that we should read all messages from O.S. if
		they are present, but if we do so, we will have to accumulate a lot of
		WM_SIZE messages when user is making a lot of resizing mouse movements.
		Big numbers of accumulated WM_SIZE messages block the application's
		pipeline and may result in crash.

		To soften the negative effect of this architecture, we can increase
		buffer sizes of Go channels, but we can not make them infinite. There
		is always a chance that a user will abuse this behaviour and cause an
		overflow. In Go language such overflow would simply result in goroutine
		lock, but Windows API can not afford such behaviour, it simply crashes.

	*/

	instance, err := getInstance()
	mustBeNoError(err)

	var app *a.App
	app, err = a.NewApp(appSettings, instance)
	mustBeNoError(err)

	err = app.Run()
	mustBeNoError(err)
}
func getInstance() (instance b.HINSTANCE, err error) {
	// Emulate hInstance for Windows API.
	var hInstance windows.Handle
	flags := uint32(windows.GET_MODULE_HANDLE_EX_FLAG_FROM_ADDRESS | windows.GET_MODULE_HANDLE_EX_FLAG_UNCHANGED_REFCOUNT)
	err = windows.GetModuleHandleEx(flags, (*uint16)(unsafe.Pointer(&mm)), &hInstance)
	if err != nil {
		return 0, err
	}

	return b.HINSTANCE(hInstance), nil
}
func mustBeNoError(err error) {
	if err != nil {
		panic(err)
	}
}
