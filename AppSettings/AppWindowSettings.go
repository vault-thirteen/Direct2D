package as

import (
	mcci "github.com/vault-thirteen/auxie/MCCI"
)

type AppWindowSettings struct {
	Name   string
	Width  mcci.Size
	Height mcci.Size
}
