package driver

import (
	"context"
	"errors"
	"fmt"

	"github.com/SmilingXinyi/desktop-agent/pkg/uia"
)

// uiaState is a single-threaded COM apartment for UI Automation.
// IUIAutomation must run on the goroutine that created it. HTTP handlers are
// concurrent, so every COM call is sent to one worker.
type uiaState struct {
	req  chan uiaReq
	done chan struct{}
}

type uiaReq struct {
	ctx  context.Context
	fn   func(*uia.Client) (any, error)
	resp chan uiaResult
}

type uiaResult struct {
	v   any
	err error
}

func (b *base) ensureUIALocked() (*uiaState, error) {
	if b.uiaIdle.L == nil {
		b.uiaIdle.L = &b.mu
	}
	if b.uiaClosed {
		return nil, errors.New("driver: closed")
	}
	if b.uia != nil {
		return b.uia, nil
	}
	s := &uiaState{
		req:  make(chan uiaReq),
		done: make(chan struct{}),
	}
	b.uia = s
	go s.loop()
	return s, nil
}

func (b *base) closeUIA() error {
	b.mu.Lock()
	if b.uiaIdle.L == nil {
		b.uiaIdle.L = &b.mu
	}
	b.uiaClosed = true
	s := b.uia
	b.uia = nil
	for b.uiaInFlight > 0 {
		b.uiaIdle.Wait()
	}
	b.mu.Unlock()
	if s == nil {
		return nil
	}
	close(s.req)
	<-s.done
	return nil
}

func (b *base) finishUIA() {
	b.mu.Lock()
	b.uiaInFlight--
	if b.uiaInFlight == 0 {
		b.uiaIdle.Broadcast()
	}
	b.mu.Unlock()
}

func (s *uiaState) loop() {
	defer close(s.done)
	client, err := uia.New()
	if err != nil {
		for req := range s.req {
			req.resp <- uiaResult{err: err}
		}
		return
	}
	defer func() { _ = client.Close() }()
	for req := range s.req {
		req.resp <- callUIA(client, req)
	}
}

func callUIA(client *uia.Client, req uiaReq) (res uiaResult) {
	defer func() {
		if rec := recover(); rec != nil {
			res = uiaResult{err: fmt.Errorf("uia: panic: %v", rec)}
		}
	}()
	if req.ctx != nil && req.ctx.Err() != nil {
		return uiaResult{err: req.ctx.Err()}
	}
	v, err := req.fn(client)
	return uiaResult{v: v, err: err}
}

func (b *base) uiaCall(ctx context.Context, fn func(*uia.Client) (any, error)) (any, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	b.mu.Lock()
	s, err := b.ensureUIALocked()
	if err != nil {
		b.mu.Unlock()
		return nil, err
	}
	b.uiaInFlight++
	b.mu.Unlock()
	defer b.finishUIA()

	resp := make(chan uiaResult, 1)
	req := uiaReq{ctx: ctx, fn: fn, resp: resp}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case s.req <- req:
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case r := <-resp:
		return r.v, mapUIA(r.err)
	}
}

func mapUIA(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, ErrUnsupported), errors.Is(err, ErrNotFound), errors.Is(err, ErrElementNotFound), errors.Is(err, ErrInvalidArgument):
		return err
	case errors.Is(err, uia.ErrUnsupported):
		return fmt.Errorf("%w: %v", ErrUnsupported, err)
	case errors.Is(err, uia.ErrInvalidString):
		return fmt.Errorf("%w: %v", ErrInvalidArgument, err)
	case errors.Is(err, uia.ErrNotFound):
		return fmt.Errorf("%w: %v", ErrNotFound, err)
	case errors.Is(err, uia.ErrPatternNotSupported):
		return fmt.Errorf("%w: %v", ErrInvalidArgument, err)
	default:
		return err
	}
}
