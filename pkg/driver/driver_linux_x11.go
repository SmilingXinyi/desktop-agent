//go:build linux && cgo

package driver

/*
#cgo LDFLAGS: -lX11
#include <X11/Xlib.h>
#include <X11/Xatom.h>
#include <X11/Xutil.h>
#include <stdlib.h>
#include <string.h>

static Display* openDisplay(void) {
	return XOpenDisplay(NULL);
}

static void closeDisplay(Display* d) {
	if (d) XCloseDisplay(d);
}

static Window rootWindow(Display* d) {
	return DefaultRootWindow(d);
}

static int getClientList(Display* d, Window** wins, unsigned long* count) {
	Atom atom = XInternAtom(d, "_NET_CLIENT_LIST", False);
	Atom actualType;
	int actualFormat;
	unsigned long nItems = 0;
	unsigned long bytesAfter = 0;
	unsigned char* prop = NULL;
	int status = XGetWindowProperty(
		d, rootWindow(d), atom, 0, 1024, False, XA_WINDOW,
		&actualType, &actualFormat, &nItems, &bytesAfter, &prop);
	if (status != Success || prop == NULL) {
		return -1;
	}
	*wins = (Window*)prop;
	*count = nItems;
	return 0;
}

static void freeProp(unsigned char* prop) {
	if (prop) XFree(prop);
}

static char* getWindowTitle(Display* d, Window w) {
	Atom netName = XInternAtom(d, "_NET_WM_NAME", False);
	Atom utf8 = XInternAtom(d, "UTF8_STRING", False);
	Atom actualType;
	int actualFormat;
	unsigned long nItems = 0;
	unsigned long bytesAfter = 0;
	unsigned char* prop = NULL;

	if (XGetWindowProperty(d, w, netName, 0, 1024, False, utf8,
		&actualType, &actualFormat, &nItems, &bytesAfter, &prop) == Success &&
		prop != NULL && nItems > 0) {
		char* out = strdup((char*)prop);
		XFree(prop);
		return out;
	}
	if (prop) XFree(prop);

	XTextProperty tp;
	memset(&tp, 0, sizeof(tp));
	if (XGetWMName(d, w, &tp) && tp.value != NULL) {
		char* out = strdup((char*)tp.value);
		XFree(tp.value);
		return out;
	}
	return NULL;
}

static char* getWMClass(Display* d, Window w) {
	XClassHint hint;
	memset(&hint, 0, sizeof(hint));
	if (XGetClassHint(d, w, &hint) == 0) {
		return NULL;
	}
	char* out = NULL;
	if (hint.res_class != NULL) {
		out = strdup(hint.res_class);
	} else if (hint.res_name != NULL) {
		out = strdup(hint.res_name);
	}
	if (hint.res_name) XFree(hint.res_name);
	if (hint.res_class) XFree(hint.res_class);
	return out;
}

static int getWindowPID(Display* d, Window w) {
	Atom atom = XInternAtom(d, "_NET_WM_PID", False);
	Atom actualType;
	int actualFormat;
	unsigned long nItems = 0;
	unsigned long bytesAfter = 0;
	unsigned char* prop = NULL;
	int pid = 0;
	if (XGetWindowProperty(d, w, atom, 0, 1, False, XA_CARDINAL,
		&actualType, &actualFormat, &nItems, &bytesAfter, &prop) == Success &&
		prop != NULL && nItems > 0) {
		pid = (int)(*((unsigned long*)prop));
	}
	if (prop) XFree(prop);
	return pid;
}

static int getWindowGeometry(Display* d, Window w, int* x, int* y, int* width, int* height) {
	Window root = 0;
	int wx = 0, wy = 0;
	unsigned int ww = 0, hh = 0, bw = 0, depth = 0;
	Window child = 0;
	int rx = 0, ry = 0;
	if (XGetGeometry(d, w, &root, &wx, &wy, &ww, &hh, &bw, &depth) == 0) {
		return -1;
	}
	if (XTranslateCoordinates(d, w, rootWindow(d), 0, 0, &rx, &ry, &child)) {
		*x = rx;
		*y = ry;
	} else {
		*x = wx;
		*y = wy;
	}
	*width = (int)ww;
	*height = (int)hh;
	return 0;
}

static Window getActiveWindow(Display* d) {
	Atom atom = XInternAtom(d, "_NET_ACTIVE_WINDOW", False);
	Atom actualType;
	int actualFormat;
	unsigned long nItems = 0;
	unsigned long bytesAfter = 0;
	unsigned char* prop = NULL;
	Window active = 0;
	if (XGetWindowProperty(d, rootWindow(d), atom, 0, 1, False, XA_WINDOW,
		&actualType, &actualFormat, &nItems, &bytesAfter, &prop) == Success &&
		prop != NULL && nItems > 0) {
		active = *((Window*)prop);
	}
	if (prop) XFree(prop);
	return active;
}

static int isVisible(Display* d, Window w) {
	XWindowAttributes attr;
	if (XGetWindowAttributes(d, w, &attr) == 0) {
		return 0;
	}
	return attr.map_state == IsViewable;
}

static int focusWindowXID(Display* d, Window w) {
	Atom atom = XInternAtom(d, "_NET_ACTIVE_WINDOW", False);
	XEvent ev;
	memset(&ev, 0, sizeof(ev));
	ev.xclient.type = ClientMessage;
	ev.xclient.window = w;
	ev.xclient.message_type = atom;
	ev.xclient.format = 32;
	ev.xclient.data.l[0] = 2;
	ev.xclient.data.l[1] = CurrentTime;
	XSendEvent(d, rootWindow(d), False,
		SubstructureRedirectMask | SubstructureNotifyMask, &ev);
	XRaiseWindow(d, w);
	XSetInputFocus(d, w, RevertToParent, CurrentTime);
	XFlush(d);
	return 0;
}
*/
import "C"

import (
	"fmt"
	"strings"
	"unsafe"
)

func listWindowsX11() ([]Window, error) {
	dpy := C.openDisplay()
	if dpy == nil {
		return nil, fmt.Errorf("driver: cannot open X display")
	}
	defer C.closeDisplay(dpy)

	var wins *C.Window
	var count C.ulong
	if C.getClientList(dpy, &wins, &count) != 0 || wins == nil {
		return nil, fmt.Errorf("driver: _NET_CLIENT_LIST unavailable")
	}
	defer C.freeProp((*C.uchar)(unsafe.Pointer(wins)))

	active := C.getActiveWindow(dpy)
	n := int(count)
	out := make([]Window, 0, n)
	slice := unsafe.Slice(wins, n)
	for _, xid := range slice {
		if C.isVisible(dpy, xid) == 0 {
			continue
		}
		titleC := C.getWindowTitle(dpy, xid)
		title := ""
		if titleC != nil {
			title = strings.TrimSpace(C.GoString(titleC))
			C.free(unsafe.Pointer(titleC))
		}
		if title == "" {
			continue
		}
		classC := C.getWMClass(dpy, xid)
		owner := ""
		if classC != nil {
			owner = C.GoString(classC)
			C.free(unsafe.Pointer(classC))
		}
		var x, y, w, h C.int
		if C.getWindowGeometry(dpy, xid, &x, &y, &w, &h) != 0 {
			continue
		}
		if int(w) < 2 || int(h) < 2 {
			continue
		}
		pid := int(C.getWindowPID(dpy, xid))
		out = append(out, Window{
			ID:       WindowID(fmt.Sprintf("xid:%d", uint64(xid))),
			Title:    title,
			Owner:    owner,
			PID:      pid,
			Bounds:   Rect{X: int(x), Y: int(y), Width: int(w), Height: int(h)},
			Focused:  xid == active,
			Visible:  true,
			OnScreen: true,
		})
	}
	return out, nil
}

func focusWindowX11(xid uint64) error {
	dpy := C.openDisplay()
	if dpy == nil {
		return fmt.Errorf("driver: cannot open X display")
	}
	defer C.closeDisplay(dpy)
	C.focusWindowXID(dpy, C.Window(xid))
	return nil
}

func parseXID(id WindowID) (uint64, error) {
	s := string(id)
	if !strings.HasPrefix(s, "xid:") {
		return 0, ErrInvalidArgument
	}
	var n uint64
	_, err := fmt.Sscanf(strings.TrimPrefix(s, "xid:"), "%d", &n)
	if err != nil || n == 0 {
		return 0, ErrInvalidArgument
	}
	return n, nil
}
