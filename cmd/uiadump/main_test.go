package main

import (
	"bytes"
	"runtime"
	"strings"
	"testing"
)

func TestElementCount(t *testing.T) {
	text := "Button name=\"x\"\n# UIA elements: 7; by type: Pane=7\n"
	if elementCount(text) != 7 {
		t.Fatalf("count = %d", elementCount(text))
	}
	if elementCount("no summary") != -1 {
		t.Fatal("missing summary")
	}
}

func TestUsageAndUnexpectedArgs(t *testing.T) {
	var out, err bytes.Buffer
	if code := run([]string{"-h"}, &out, &err); code != 0 {
		t.Fatalf("help code %d\n%s", code, err.String())
	}
	if !strings.Contains(err.String(), "新建任务") {
		t.Fatalf("help missing example:\n%s", err.String())
	}
	out.Reset()
	err.Reset()
	if code := run([]string{"extra"}, &out, &err); code != 2 {
		t.Fatalf("args code %d", code)
	}
	out.Reset()
	err.Reset()
	if code := run([]string{"-view", "sideways"}, &out, &err); code != 2 {
		t.Fatalf("view code %d", code)
	}
	out.Reset()
	err.Reset()
	if code := run([]string{"-control", "NotAControl", "-dump", "-hwnd", "0x10"}, &out, &err); code != 2 {
		t.Fatalf("control code %d\n%s", code, err.String())
	}
}

func TestSelectorFlags(t *testing.T) {
	var out, err bytes.Buffer
	if code := run([]string{"-path", "nope"}, &out, &err); code != 2 {
		t.Fatalf("path code %d err %s", code, err.String())
	}
	out.Reset()
	err.Reset()
	if code := run([]string{"-at", "1"}, &out, &err); code != 2 {
		t.Fatalf("point code %d err %s", code, err.String())
	}
	if runtime.GOOS == "windows" {
		return
	}
	out.Reset()
	err.Reset()
	code := run([]string{"-at", "10,20"}, &out, &err)
	if code != 2 || !strings.Contains(err.String(), "not supported") {
		t.Fatalf("at off-windows code=%d err=%s", code, err.String())
	}
}

func TestListRequiresWindows(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("window enumeration is available on Windows")
	}
	var out, err bytes.Buffer
	code := run(nil, &out, &err)
	if code != 2 || !strings.Contains(err.String(), "not supported") {
		t.Fatalf("code=%d err=%s out=%s", code, err.String(), out.String())
	}
}
