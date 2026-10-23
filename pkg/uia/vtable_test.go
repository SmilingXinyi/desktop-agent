package uia

import "testing"

// Slot numbers are the positions in UIAutomationClient.h (Windows SDK 7.1):
// IUnknown's three methods, then each virtual method in declaration order.
// These assertions run on every GOOS so a reordering is caught without a
// Windows desktop.

func TestVTableOrder(t *testing.T) {
	noDups(t, "IUIAutomation", methodsAutomation)
	noDups(t, "IUIAutomationElement", methodsElement)
	noDups(t, "IUIAutomationTreeWalker", methodsWalker)
	noDups(t, "IUIAutomationElementArray", methodsArray)
	noDups(t, "IUIAutomationInvokePattern", methodsInvoke)
	noDups(t, "IUIAutomationValuePattern", methodsValue)

	if len(methodsAutomation) != 58 || methodsAutomation[len(methodsAutomation)-1] != "ElementFromIAccessibleBuildCache" {
		t.Fatalf("IUIAutomation len=%d last=%s", len(methodsAutomation), methodsAutomation[len(methodsAutomation)-1])
	}
	if len(methodsElement) != 85 || methodsElement[len(methodsElement)-1] != "GetClickablePoint" {
		t.Fatalf("IUIAutomationElement len=%d last=%s", len(methodsElement), methodsElement[len(methodsElement)-1])
	}
	if len(methodsWalker) != 16 || methodsWalker[len(methodsWalker)-1] != "get_Condition" {
		t.Fatalf("IUIAutomationTreeWalker len=%d last=%s", len(methodsWalker), methodsWalker[len(methodsWalker)-1])
	}
	if len(methodsArray) != 5 {
		t.Fatalf("IUIAutomationElementArray len=%d", len(methodsArray))
	}
	if len(methodsInvoke) != 4 {
		t.Fatalf("IUIAutomationInvokePattern len=%d", len(methodsInvoke))
	}
	if len(methodsValue) != 8 {
		t.Fatalf("IUIAutomationValuePattern len=%d", len(methodsValue))
	}

	want := []struct {
		methods []string
		name    string
		index   int
	}{
		{methodsAutomation, "ElementFromHandle", 6},
		{methodsAutomation, "get_ControlViewWalker", 14},
		{methodsAutomation, "get_RawViewWalker", 16},
		{methodsAutomation, "CreateTrueCondition", 21},
		{methodsAutomation, "CreatePropertyCondition", 23},
		{methodsAutomation, "CreateAndCondition", 25},
		{methodsElement, "FindFirst", 5},
		{methodsElement, "FindAll", 6},
		{methodsElement, "GetCurrentPatternAs", 14},
		{methodsElement, "get_CurrentProcessId", 20},
		{methodsElement, "get_CurrentControlType", 21},
		{methodsElement, "get_CurrentName", 23},
		{methodsElement, "get_CurrentIsKeyboardFocusable", 27},
		{methodsElement, "get_CurrentIsEnabled", 28},
		{methodsElement, "get_CurrentAutomationId", 29},
		{methodsElement, "get_CurrentClassName", 30},
		{methodsElement, "get_CurrentHelpText", 31},
		{methodsElement, "get_CurrentNativeWindowHandle", 36},
		{methodsElement, "get_CurrentIsOffscreen", 38},
		{methodsElement, "get_CurrentFrameworkId", 40},
		{methodsElement, "get_CurrentBoundingRectangle", 43},
		{methodsElement, "GetClickablePoint", 84},
		{methodsWalker, "GetFirstChildElement", 4},
		{methodsWalker, "GetNextSiblingElement", 6},
		{methodsArray, "get_Length", 3},
		{methodsArray, "GetElement", 4},
		{methodsInvoke, "Invoke", 3},
		{methodsValue, "SetValue", 3},
		{methodsValue, "get_CurrentValue", 4},
	}
	for _, tc := range want {
		if tc.methods[tc.index] != tc.name {
			t.Errorf("slot %d = %q, want %q", tc.index, tc.methods[tc.index], tc.name)
		}
	}

	// Call sites use these variables. They must stay equal to the slots above.
	if slotElementFromHandle != 6 ||
		slotRawViewWalker != 16 ||
		slotControlViewWalker != 14 ||
		slotCreateTrueCondition != 21 ||
		slotCreatePropertyCondition != 23 ||
		slotCreateAndCondition != 25 ||
		slotFindFirst != 5 ||
		slotFindAll != 6 ||
		slotGetCurrentPatternAs != 14 ||
		slotCurrentName != 23 ||
		slotCurrentControlType != 21 ||
		slotCurrentIsEnabled != 28 ||
		slotCurrentAutomationID != 29 ||
		slotCurrentClassName != 30 ||
		slotCurrentBoundingRectangle != 43 ||
		slotCurrentNativeWindowHandle != 36 ||
		slotWalkerFirstChild != 4 ||
		slotWalkerNextSibling != 6 ||
		slotArrayLength != 3 ||
		slotArrayGetElement != 4 ||
		slotInvoke != 3 ||
		slotValueSetValue != 3 ||
		slotValueCurrentValue != 4 {
		t.Fatal("exported slot variable drifted from UIAutomationClient.h")
	}
}

func noDups(t *testing.T, name string, methods []string) {
	t.Helper()
	seen := map[string]int{}
	for i, m := range methods {
		if m == "" {
			t.Fatalf("%s: empty name at %d", name, i)
		}
		if prev, ok := seen[m]; ok {
			t.Fatalf("%s: duplicate %s at %d and %d", name, m, prev, i)
		}
		seen[m] = i
	}
}
