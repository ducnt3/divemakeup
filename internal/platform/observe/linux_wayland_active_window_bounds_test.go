//go:build linux

package observe

import (
	"context"
	"testing"

	"github.com/godbus/dbus/v5"

	"github.com/web-casa/divemakeup/internal/domain"
)

func TestWaylandActiveWindowBoundsCoverAllOutputsBeforeStreams(t *testing.T) {
	outs := []domain.DisplayInfo{
		{ID: "0", LogicalBounds: domain.Rect{X: 0, Y: 0, Width: 1536, Height: 864}, ScaleFactor: 1.25, IsPrimary: true},
		{ID: "1", LogicalBounds: domain.Rect{X: 1536, Y: 0, Width: 2048, Height: 1152}, ScaleFactor: 1.25},
	}
	b := newLinuxWaylandBackendWithOptions(linuxWaylandOptions{
		enumerateOutputs: func(context.Context) ([]domain.DisplayInfo, error) { return outs, nil },
		isLocked:         func(context.Context, *dbus.Conn) bool { return false },
	})
	win, _, err := b.ActiveWindow(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []domain.Point{{X: 100, Y: 100}, {X: 2560, Y: 500}} {
		if !win.Bounds.Contains(p) {
			t.Fatalf("point %+v outside desktop bounds %+v", p, win.Bounds)
		}
	}
}
