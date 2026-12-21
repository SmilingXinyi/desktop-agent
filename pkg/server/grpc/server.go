// Package grpc exposes Driver capabilities via gRPC.
package grpc

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"net"
	"strings"

	agentv1 "github.com/SmilingXinyi/desktop-agent/api/v1"
	"github.com/SmilingXinyi/desktop-agent/config"
	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/SmilingXinyi/desktop-agent/pkg/pointer"
	"github.com/SmilingXinyi/desktop-agent/pkg/utils/dpi"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Server implements agentv1.AgentServer.
type Server struct {
	agentv1.UnimplementedAgentServer
	cfg config.Config
	drv driver.Driver
	// frames remembers the latest successful Capture for ClickImage mapping.
	frames pointer.Session
}

// New creates a gRPC agent service.
func New(cfg config.Config, drv driver.Driver) *Server {
	return &Server{cfg: cfg, drv: drv}
}

// Start listens on cfg.Server.GRPCAddr until ctx is done.
func Start(ctx context.Context, cfg config.Config, drv driver.Driver) error {
	ln, err := net.Listen("tcp", cfg.Server.GRPCAddr)
	if err != nil {
		return err
	}
	gs := grpc.NewServer()
	agentv1.RegisterAgentServer(gs, New(cfg, drv))
	errCh := make(chan error, 1)
	go func() { errCh <- gs.Serve(ln) }()
	select {
	case <-ctx.Done():
		gs.GracefulStop()
		return nil
	case err := <-errCh:
		return err
	}
}

func (s *Server) Health(context.Context, *agentv1.HealthRequest) (*agentv1.HealthResponse, error) {
	return &agentv1.HealthResponse{Ok: true, Platform: s.drv.Platform()}, nil
}

func (s *Server) ListWindows(ctx context.Context, _ *agentv1.ListWindowsRequest) (*agentv1.ListWindowsResponse, error) {
	list, err := s.drv.ListWindows(ctx)
	if err != nil {
		return nil, mapErr(err)
	}
	out := &agentv1.ListWindowsResponse{Windows: make([]*agentv1.Window, 0, len(list))}
	for _, w := range list {
		out.Windows = append(out.Windows, toProtoWindow(w))
	}
	return out, nil
}

func (s *Server) FocusWindow(ctx context.Context, req *agentv1.WindowIdRequest) (*agentv1.Ack, error) {
	if err := s.drv.FocusWindow(ctx, driver.WindowID(req.GetId())); err != nil {
		return nil, mapErr(err)
	}
	return &agentv1.Ack{Ok: true}, nil
}

func (s *Server) LockWindow(ctx context.Context, req *agentv1.WindowIdRequest) (*agentv1.Ack, error) {
	if err := s.drv.LockWindow(ctx, driver.WindowID(req.GetId())); err != nil {
		return nil, mapErr(err)
	}
	return &agentv1.Ack{Ok: true}, nil
}

func (s *Server) UnlockWindow(ctx context.Context, _ *agentv1.UnlockWindowRequest) (*agentv1.Ack, error) {
	if err := s.drv.UnlockWindow(ctx); err != nil {
		return nil, mapErr(err)
	}
	return &agentv1.Ack{Ok: true}, nil
}

func (s *Server) ListDisplays(ctx context.Context, _ *agentv1.ListDisplaysRequest) (*agentv1.ListDisplaysResponse, error) {
	list, err := s.drv.ListDisplays(ctx)
	if err != nil {
		return nil, mapErr(err)
	}
	out := &agentv1.ListDisplaysResponse{Displays: make([]*agentv1.Display, 0, len(list))}
	for _, d := range list {
		out.Displays = append(out.Displays, &agentv1.Display{
			Index:   int32(d.Index),
			Bounds:  toProtoRect(d.Bounds),
			Primary: d.Primary,
		})
	}
	return out, nil
}

func (s *Server) GetScale(context.Context, *agentv1.GetScaleRequest) (*agentv1.GetScaleResponse, error) {
	info := dpi.DefaultInfo()
	return &agentv1.GetScaleResponse{
		Factor:   info.Factor,
		Dpi:      info.DPI,
		Coords:   info.Coords,
		Platform: s.drv.Platform(),
	}, nil
}

func (s *Server) Capture(ctx context.Context, req *agentv1.CaptureRequest) (*agentv1.CaptureResponse, error) {
	mode := strings.ToLower(req.GetMode())
	if mode == "" {
		mode = "display"
	}
	var rect *driver.Rect
	if r := req.GetRect(); r != nil {
		rect = &driver.Rect{X: int(r.X), Y: int(r.Y), Width: int(r.Width), Height: int(r.Height)}
	}
	screen, err := pointer.ScreenRect(ctx, s.drv, mode, int(req.GetDisplayIndex()), rect, driver.WindowID(req.GetWindowId()))
	if err != nil {
		return nil, mapErr(err)
	}
	var img image.Image
	opts := driver.CaptureOptions{IncludeCursor: req.GetIncludeCursor()}
	switch mode {
	case "display":
		img, err = s.drv.CaptureDisplay(ctx, int(req.GetDisplayIndex()), opts)
	case "rect":
		img, err = s.drv.CaptureRect(ctx, screen.ToImageRect(), opts)
	case "window":
		img, err = s.drv.CaptureWindow(ctx, driver.WindowID(req.GetWindowId()), opts)
	default:
		return nil, status.Error(codes.InvalidArgument, "mode must be display|rect|window")
	}
	if err != nil {
		return nil, mapErr(err)
	}
	frame, err := pointer.FrameFromImage(img, screen)
	if err != nil {
		return nil, mapErr(err)
	}
	resp, err := encodeImage(img, req.GetFormat(), int(req.GetQuality()), s.cfg.Capture.JPEGQuality)
	if err != nil {
		return nil, err
	}
	s.frames.Store(frame)
	resp.Frame = frameToProto(frame)
	return resp, nil
}

func (s *Server) ClickImage(ctx context.Context, req *agentv1.ClickImageRequest) (*agentv1.ClickImageResponse, error) {
	frame, err := pointer.Resolve(&s.frames, frameFromProto(req.GetFrame()), int(req.GetViewWidth()), int(req.GetViewHeight()))
	if err != nil {
		return nil, mapErr(err)
	}
	sx, sy, err := pointer.Click(ctx, s.drv, frame, int(req.GetX()), int(req.GetY()), driver.MouseButton(req.GetButton()), req.GetDouble())
	if err != nil {
		return nil, mapErr(err)
	}
	return &agentv1.ClickImageResponse{
		Ok: true, ScreenX: int32(sx), ScreenY: int32(sy), Frame: frameToProto(frame),
	}, nil
}

func (s *Server) MoveImage(ctx context.Context, req *agentv1.MoveImageRequest) (*agentv1.MoveImageResponse, error) {
	frame, err := pointer.Resolve(&s.frames, frameFromProto(req.GetFrame()), int(req.GetViewWidth()), int(req.GetViewHeight()))
	if err != nil {
		return nil, mapErr(err)
	}
	sx, sy, err := pointer.Move(ctx, s.drv, frame, int(req.GetX()), int(req.GetY()), req.GetSmooth())
	if err != nil {
		return nil, mapErr(err)
	}
	return &agentv1.MoveImageResponse{
		Ok: true, ScreenX: int32(sx), ScreenY: int32(sy), Frame: frameToProto(frame),
	}, nil
}

func (s *Server) DragImage(ctx context.Context, req *agentv1.DragImageRequest) (*agentv1.DragImageResponse, error) {
	frame, err := pointer.Resolve(&s.frames, frameFromProto(req.GetFrame()), int(req.GetViewWidth()), int(req.GetViewHeight()))
	if err != nil {
		return nil, mapErr(err)
	}
	x1, y1, x2, y2, err := pointer.Drag(ctx, s.drv, frame, int(req.GetFromX()), int(req.GetFromY()), int(req.GetToX()), int(req.GetToY()), driver.MouseButton(req.GetButton()))
	if err != nil {
		return nil, mapErr(err)
	}
	return &agentv1.DragImageResponse{
		Ok:          true,
		FromScreenX: int32(x1), FromScreenY: int32(y1),
		ToScreenX: int32(x2), ToScreenY: int32(y2),
		Frame: frameToProto(frame),
	}, nil
}

func (s *Server) MouseMove(ctx context.Context, req *agentv1.MouseMoveRequest) (*agentv1.Ack, error) {
	if err := s.drv.MouseMove(ctx, int(req.GetX()), int(req.GetY()), req.GetSmooth()); err != nil {
		return nil, mapErr(err)
	}
	return &agentv1.Ack{Ok: true}, nil
}

func (s *Server) MouseClick(ctx context.Context, req *agentv1.MouseClickRequest) (*agentv1.Ack, error) {
	if req.GetHasXy() {
		if err := s.drv.MouseMove(ctx, int(req.GetX()), int(req.GetY()), false); err != nil {
			return nil, mapErr(err)
		}
	}
	btn := driver.MouseButton(req.GetButton())
	if btn == "" {
		btn = driver.MouseLeft
	}
	if err := s.drv.MouseClick(ctx, btn, req.GetDouble()); err != nil {
		return nil, mapErr(err)
	}
	return &agentv1.Ack{Ok: true}, nil
}

func (s *Server) MouseDrag(ctx context.Context, req *agentv1.MouseDragRequest) (*agentv1.Ack, error) {
	btn := driver.MouseButton(req.GetButton())
	if btn == "" {
		btn = driver.MouseLeft
	}
	if err := s.drv.MouseDrag(ctx, int(req.GetFromX()), int(req.GetFromY()), int(req.GetToX()), int(req.GetToY()), btn); err != nil {
		return nil, mapErr(err)
	}
	return &agentv1.Ack{Ok: true}, nil
}

func (s *Server) KeyTap(ctx context.Context, req *agentv1.KeyTapRequest) (*agentv1.Ack, error) {
	if err := s.drv.KeyTap(ctx, req.GetKey(), req.GetModifiers()...); err != nil {
		return nil, mapErr(err)
	}
	return &agentv1.Ack{Ok: true}, nil
}

func (s *Server) KeyShortcut(ctx context.Context, req *agentv1.KeyShortcutRequest) (*agentv1.KeyShortcutResponse, error) {
	key, mods, err := driver.ParseShortcut(req.GetKeys())
	if err != nil {
		return nil, mapErr(err)
	}
	if err := s.drv.KeyTap(ctx, key, mods...); err != nil {
		return nil, mapErr(err)
	}
	return &agentv1.KeyShortcutResponse{
		Ok:        true,
		Keys:      req.GetKeys(),
		Key:       key,
		Modifiers: mods,
	}, nil
}

func (s *Server) TypeText(ctx context.Context, req *agentv1.TypeTextRequest) (*agentv1.Ack, error) {
	if err := s.drv.TypeText(ctx, req.GetText()); err != nil {
		return nil, mapErr(err)
	}
	return &agentv1.Ack{Ok: true}, nil
}

func (s *Server) OpenApp(ctx context.Context, req *agentv1.OpenAppRequest) (*agentv1.OpenAppResponse, error) {
	opts := driver.OpenAppOptions{
		Name: req.GetName(),
		Path: req.GetPath(),
		URI:  req.GetUri(),
		Args: req.GetArgs(),
	}
	if err := s.drv.OpenApp(ctx, opts); err != nil {
		return nil, mapErr(err)
	}
	return &agentv1.OpenAppResponse{Ok: true, Target: opts.Target()}, nil
}

func (s *Server) Exec(ctx context.Context, req *agentv1.ExecRequest) (*agentv1.ExecResponse, error) {
	opts := driver.ExecOptions{
		Command:   req.GetCommand(),
		Args:      req.GetArgs(),
		Shell:     req.GetShell(),
		Dir:       req.GetDir(),
		TimeoutMs: int(req.GetTimeoutMs()),
		Detach:    req.GetDetach(),
	}
	res, err := s.drv.Exec(ctx, opts)
	if err != nil {
		return nil, mapErr(err)
	}
	return &agentv1.ExecResponse{
		Ok:       res.OK,
		ExitCode: int32(res.ExitCode),
		Stdout:   res.Stdout,
		Stderr:   res.Stderr,
		TimedOut: res.TimedOut,
		Detached: res.Detached,
		Pid:      int32(res.PID),
	}, nil
}

func encodeImage(img image.Image, format string, quality, defaultQuality int) (*agentv1.CaptureResponse, error) {
	if quality <= 0 {
		quality = defaultQuality
	}
	var buf bytes.Buffer
	mime := "image/png"
	switch strings.ToLower(format) {
	case "jpg", "jpeg":
		mime = "image/jpeg"
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
			return nil, err
		}
	default:
		if err := png.Encode(&buf, img); err != nil {
			return nil, err
		}
	}
	return &agentv1.CaptureResponse{Mime: mime, Data: buf.Bytes()}, nil
}

func toProtoWindow(w driver.Window) *agentv1.Window {
	return &agentv1.Window{
		Id:       string(w.ID),
		Title:    w.Title,
		Owner:    w.Owner,
		Pid:      int32(w.PID),
		Bounds:   toProtoRect(w.Bounds),
		Focused:  w.Focused,
		Visible:  w.Visible,
		OnScreen: w.OnScreen,
	}
}

func frameToProto(f pointer.Frame) *agentv1.CaptureFrame {
	return &agentv1.CaptureFrame{
		ImageWidth:   int32(f.ImageWidth),
		ImageHeight:  int32(f.ImageHeight),
		OriginX:      int32(f.OriginX),
		OriginY:      int32(f.OriginY),
		ScreenWidth:  int32(f.ScreenWidth),
		ScreenHeight: int32(f.ScreenHeight),
	}
}

func frameFromProto(f *agentv1.CaptureFrame) *pointer.Frame {
	if f == nil {
		return nil
	}
	return &pointer.Frame{
		ImageWidth:   int(f.GetImageWidth()),
		ImageHeight:  int(f.GetImageHeight()),
		OriginX:      int(f.GetOriginX()),
		OriginY:      int(f.GetOriginY()),
		ScreenWidth:  int(f.GetScreenWidth()),
		ScreenHeight: int(f.GetScreenHeight()),
	}
}

func toProtoRect(r driver.Rect) *agentv1.Rect {
	return &agentv1.Rect{
		X:      int32(r.X),
		Y:      int32(r.Y),
		Width:  int32(r.Width),
		Height: int32(r.Height),
	}
}

func mapErr(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, driver.ErrNotFound), errors.Is(err, driver.ErrElementNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, driver.ErrInvalidArgument):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, driver.ErrUnsupported):
		return status.Error(codes.Unimplemented, err.Error())
	case errors.Is(err, driver.ErrNotLocked):
		return status.Error(codes.FailedPrecondition, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}
