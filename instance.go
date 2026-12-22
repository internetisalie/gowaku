package gowaku

// Instance owns the right to run until Close, including while the application
// saves its state after Run. A nil Instance leaves the application unrestricted.
type Instance struct {
	start   func(*WindowHandle) func()
	release func()
}

// Close releases the name. Call it once, after Run and all shutdown work.
func (i *Instance) Close() {
	i.release()
}

// ActivateWith asks the desktop to activate this window. On Wayland token is
// the launcher's XDG_ACTIVATION_TOKEN, or empty for a request without one.
// The compositor decides whether to raise the window.
func (h *WindowHandle) ActivateWith(token string) {
	w := h.window
	if !h.app.alive(w) {
		return
	}
	if w.hidden {
		w.show()
	}
	if a, ok := w.native.(interface{ ActivateWith(string) }); ok {
		a.ActivateWith(token)
	} else {
		w.native.Activate()
	}
}
