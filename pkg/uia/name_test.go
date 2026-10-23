package uia

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalizeName(t *testing.T) {
	raw := "\uE65F 新建任务"
	if got := NormalizeName(raw); got != "新建任务" {
		t.Fatalf("normalize %q", got)
	}
	if !nameMatches(raw, "新建任务", false, true) {
		t.Fatal("normalized substring")
	}
	if !nameMatches(raw, "新建任务", true, true) {
		t.Fatal("normalized exact")
	}
	if nameMatches(raw, "新建任务", true, false) {
		t.Fatal("raw exact must keep the icon glyph")
	}
	if !nameMatches(raw, "新建任务", false, false) {
		t.Fatal("raw substring still matches the label")
	}
	if got := NormalizeName("\U000F0001 ok "); got != "ok" {
		t.Fatalf("supplementary private use: %q", got)
	}
	if nameMatches("  plain  ", "plain", true, true) == false {
		t.Fatal("trim")
	}
	// A query that is only the icon glyph stays a raw comparison.
	if nameMatches(raw, "\uE65F", false, true) == false {
		t.Fatal("icon-only query")
	}
}

func TestPlanConditionNormalize(t *testing.T) {
	p := planCondition(Condition{Name: "新建任务", Exact: true, Normalize: true, ControlType: ControlButton})
	if p.Name != "" || p.PostName != "新建任务" || !p.PostExact || !p.Normalize || p.Control != ControlButton || p.UseTrue {
		t.Fatalf("normalized exact must be an in-process filter: %+v", p)
	}
	p = planCondition(Condition{Name: "迅雷", Exact: true})
	if p.Name != "迅雷" || p.PostName != "" || p.Normalize {
		t.Fatalf("raw exact stays a property condition: %+v", p)
	}
}

func TestPackPoint(t *testing.T) {
	if packPoint(10, 20) != 10|uint64(20)<<32 {
		t.Fatalf("positive %x", packPoint(10, 20))
	}
	got := packPoint(-1, -2)
	if uint32(got) != 0xFFFFFFFF || uint32(got>>32) != 0xFFFFFFFE {
		t.Fatalf("negative %x", got)
	}
}

func TestParseSelectors(t *testing.T) {
	path, err := ParseIndexPath("0/2/1")
	if err != nil || FormatIndexPath(path) != "0/2/1" {
		t.Fatalf("path %v %v", path, err)
	}
	path, err = ParseIndexPath("3,0,13")
	if err != nil || len(path) != 3 || path[2] != 13 {
		t.Fatalf("comma path %v %v", path, err)
	}
	if _, err := ParseIndexPath(""); err == nil {
		t.Fatal("empty path")
	}
	if _, err := ParseIndexPath("1/-2"); err == nil {
		t.Fatal("negative")
	}
	id, err := ParseRuntimeID("42.7.1")
	if err != nil || FormatRuntimeID(id) != "42.7.1" {
		t.Fatalf("runtime id %v %v", id, err)
	}
	id, err = ParseRuntimeID("42,7,1")
	if err != nil || len(id) != 3 || id[0] != 42 {
		t.Fatalf("comma runtime id %v %v", id, err)
	}
	x, y, err := ParsePoint("-10,20")
	if err != nil || x != -10 || y != 20 {
		t.Fatalf("point %d %d %v", x, y, err)
	}
	if _, _, err := ParsePoint("1"); err == nil {
		t.Fatal("point needs two values")
	}
}

func TestAtPathAndSnapshotNil(t *testing.T) {
	var el *Element
	if _, err := el.AtPath(ViewRaw, nil); err != ErrReleased {
		t.Fatalf("AtPath %v", err)
	}
	if _, err := el.FindRuntimeID(ViewRaw, []int32{1}, 0); err != ErrReleased {
		t.Fatalf("FindRuntimeID %v", err)
	}
	if _, err := el.IndexPaths(ViewRaw, nil, 1); err != ErrReleased {
		t.Fatalf("IndexPaths %v", err)
	}
	if _, err := (&Element{}).FindRuntimeID(ViewRaw, nil, 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("empty runtime id %v", err)
	}
	// A failed property-condition lookup must fall through to the walk.
	// An empty element fails that walk as released, which is not ErrUnsupported.
	if _, err := (&Element{}).FindRuntimeID(ViewRaw, []int32{1, 2}, 1); !errors.Is(err, ErrReleased) {
		t.Fatalf("runtime id fallback %v", err)
	}
	if _, _, _, err := Snapshot(nil, DumpOptions{}); err != ErrReleased {
		t.Fatalf("Snapshot %v", err)
	}
}

func TestValidateBSTR(t *testing.T) {
	if err := validateBSTR("新建任务"); err != nil {
		t.Fatal(err)
	}
	if err := validateBSTR(""); err != nil {
		t.Fatal(err)
	}
	if err := validateBSTR("a\x00b"); err == nil || !strings.Contains(err.Error(), "NUL") {
		t.Fatalf("%v", err)
	}
}

func TestClampDumpOptions(t *testing.T) {
	got := clampDumpOptions(DumpOptions{})
	if got.MaxDepth != defaultDumpDepth || got.MaxCount != defaultDumpCount {
		t.Fatalf("defaults %+v", got)
	}
	got = clampDumpOptions(DumpOptions{MaxDepth: -1, MaxCount: -5})
	if got.MaxDepth != defaultDumpDepth || got.MaxCount != defaultDumpCount {
		t.Fatalf("negative %+v", got)
	}
	got = clampDumpOptions(DumpOptions{MaxDepth: 10, MaxCount: 50})
	if got.MaxDepth != 10 || got.MaxCount != 50 {
		t.Fatalf("in range %+v", got)
	}
	got = clampDumpOptions(DumpOptions{MaxDepth: 1000, MaxCount: 1 << 30})
	if got.MaxDepth != maxDumpDepth || got.MaxCount != maxDumpCount {
		t.Fatalf("clamped %+v", got)
	}
}

func TestVisibleFilter(t *testing.T) {
	hidden := Window{Visible: false, Title: "a"}
	shown := Window{Visible: true, Title: "a"}
	no := false
	yes := true
	if (WindowFilter{Visible: &yes}).Match(hidden) {
		t.Fatal("visible=true matched hidden")
	}
	if !(WindowFilter{Visible: &no}).Match(hidden) {
		t.Fatal("visible=false should match hidden")
	}
	if (WindowFilter{Visible: &no}).Match(shown) {
		t.Fatal("visible=false matched shown")
	}
}
