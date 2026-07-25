package driver

import "testing"

func TestFilterWindows(t *testing.T) {
	list := []Window{
		{ID: "a", Title: "Editor", Owner: "code", PID: 1},
		{ID: "b", Title: "Browser", Owner: "chrome", PID: 2},
		{ID: "c", Title: "Terminal", Owner: "gnome-terminal", PID: 3},
	}
	got := FilterWindows(list, WindowFilter{Contains: "edit"})
	if len(got) != 1 || got[0].ID != "a" {
		t.Fatalf("contains edit: %+v", got)
	}
	got = FilterWindows(list, WindowFilter{TitleExact: "Browser"})
	if len(got) != 1 || got[0].ID != "b" {
		t.Fatalf("title exact: %+v", got)
	}
	got = FilterWindows(list, WindowFilter{PID: 3})
	if len(got) != 1 || got[0].ID != "c" {
		t.Fatalf("pid: %+v", got)
	}
	got = FilterWindows(list, WindowFilter{})
	if len(got) != 3 {
		t.Fatalf("empty filter: %d", len(got))
	}
}
