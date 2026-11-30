package c

import b "github.com/vault-thirteen/auxie/os/win32/base"

type Resizing struct {
	isActive bool
	history  []ResizeHistoryItem
}

func NewResizing() (r *Resizing) {
	r = &Resizing{
		isActive: false,
		history:  make([]ResizeHistoryItem, 0),
	}

	return r
}

func (r *Resizing) SetActive() {
	r.isActive = true
}
func (r *Resizing) SetInactive() {
	r.isActive = false
}
func (r *Resizing) IsActive() (isActive bool) {
	return r.isActive
}
func (r *Resizing) RememberState(width, height b.UINT32, wParam b.WPARAM) {
	item := ResizeHistoryItem{
		Width:  width,
		Height: height,
		WParam: wParam,
	}

	r.history = append(r.history, item)
}
func (r *Resizing) GetLastState() (state *ResizeHistoryItem) {
	if len(r.history) == 0 {
		return nil
	}

	idxLast := len(r.history) - 1
	return &r.history[idxLast]
}
func (r *Resizing) ResetHistory() {
	r.history = make([]ResizeHistoryItem, 0)
}
