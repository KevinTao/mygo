package ui_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The two themes have identical built-in fields. A change to the
// extension alone reaches layout and paint in the same frame.
func TestElementThemeKeyFirstFrame(t *testing.T) {
	key := ui.NewThemeKey[float32]()
	base := ui.LightTheme()
	base.InactiveAccent = style.RGB(45, 45, 45)
	local := ui.NewSignal(key.With(base, 40))
	var el ui.Element
	var painted float32
	var mounts int
	tt := ui.NewTester(func() {
		ui.Themed(local).Children(func() {
			mounts++
			el = ui.ButtonBase().Label("keep")
			el.Style(style.Height(20), style.Width(func() float32 {
				v, ok := key.Lookup(el.Theme())
				if !ok {
					t.Fatal("missing key")
				}
				return v
			})).Draw(func(p *ui.Painter, _ ui.Rect) { painted, _ = key.Lookup(p.Theme()) })
		})
	}, 220, 100)
	defer tt.Close()
	if err := tt.Focus("keep"); err != nil {
		t.Fatal(err)
	}
	for _, on := range []bool{true, false, true} {
		tt.SetWindowActive(on)
		for _, w := range []float32{40, 120, 70} {
			local.Set(key.With(base, w))
			tt.Frame()
			if el.Bounds().W != w || painted != w || mounts != 1 || !tt.Focused("keep") {
				t.Fatalf("active %v bounds %v paint %g mounts %d", on, el.Bounds(), painted, mounts)
			}
		}
	}
	if len(tt.Untracked())+len(tt.OwnedWrites()) != 0 {
		t.Fatalf("diagnostic %v %v", tt.Untracked(), tt.OwnedWrites())
	}
}
