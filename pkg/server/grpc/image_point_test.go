package grpc

import (
	"context"
	"fmt"
	"testing"

	agentv1 "github.com/SmilingXinyi/desktop-agent/api/v1"
	"github.com/SmilingXinyi/desktop-agent/config"
	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/SmilingXinyi/desktop-agent/pkg/driver/fake"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestClickImageMapsCaptureFrame(t *testing.T) {
	drv := &fake.Driver{
		ImageScale: 2,
		Displays: []driver.Display{{
			Index:   0,
			Bounds:  driver.Rect{X: 100, Y: 50, Width: 200, Height: 100},
			Primary: true,
		}},
	}
	srv := New(config.Default(), drv)
	ctx := context.Background()

	capRes, err := srv.Capture(ctx, &agentv1.CaptureRequest{Mode: "display"})
	if err != nil {
		t.Fatal(err)
	}
	f := capRes.GetFrame()
	if f.GetImageWidth() != 400 || f.GetImageHeight() != 200 || f.GetOriginX() != 100 || f.GetOriginY() != 50 || f.GetScreenWidth() != 200 || f.GetScreenHeight() != 100 {
		t.Fatalf("frame=%+v", f)
	}

	clicked, err := srv.ClickImage(ctx, &agentv1.ClickImageRequest{X: 0, Y: 0, Button: "left"})
	if err != nil {
		t.Fatal(err)
	}
	if !clicked.GetOk() || clicked.GetScreenX() != 100 || clicked.GetScreenY() != 50 {
		t.Fatalf("clicked=%+v", clicked)
	}
	if drv.CursorX != 100 || drv.CursorY != 50 {
		t.Fatalf("cursor=%d,%d", drv.CursorX, drv.CursorY)
	}

	_, err = New(config.Default(), &fake.Driver{}).ClickImage(ctx, &agentv1.ClickImageRequest{X: 1, Y: 1})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("missing frame err=%v", err)
	}
}

func TestMapErrElementNotFound(t *testing.T) {
	err := mapErr(fmt.Errorf("%w: missing", driver.ErrElementNotFound))
	if status.Code(err) != codes.NotFound {
		t.Fatalf("code=%v err=%v", status.Code(err), err)
	}
}
