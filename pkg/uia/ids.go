package uia

import (
	"fmt"
	"strings"
)

// Property identifiers from UIAutomationClient.h (Windows SDK 7.1).
// Later SDKs append new identifiers; these values do not change.
const (
	PropRuntimeID          int32 = 30000
	PropBoundingRectangle  int32 = 30001
	PropProcessID          int32 = 30002
	PropControlType        int32 = 30003
	PropLocalizedControl   int32 = 30004
	PropName               int32 = 30005
	PropIsEnabled          int32 = 30010
	PropAutomationID       int32 = 30011
	PropClassName          int32 = 30012
	PropHelpText           int32 = 30013
	PropNativeWindowHandle int32 = 30020
	PropIsOffscreen        int32 = 30022
	PropFrameworkID        int32 = 30024
)

// Pattern identifiers from UIAutomationClient.h.
const (
	PatternInvoke int32 = 10000
	PatternValue  int32 = 10002
)

// ControlType is a UI Automation control type identifier.
type ControlType int32

// Control type identifiers from UIAutomationClient.h (Windows SDK 7.1).
// The header's list ends at Separator (50038).
const (
	ControlButton      ControlType = 50000
	ControlCalendar    ControlType = 50001
	ControlCheckBox    ControlType = 50002
	ControlComboBox    ControlType = 50003
	ControlEdit        ControlType = 50004
	ControlHyperlink   ControlType = 50005
	ControlImage       ControlType = 50006
	ControlListItem    ControlType = 50007
	ControlList        ControlType = 50008
	ControlMenu        ControlType = 50009
	ControlMenuBar     ControlType = 50010
	ControlMenuItem    ControlType = 50011
	ControlProgressBar ControlType = 50012
	ControlRadioButton ControlType = 50013
	ControlScrollBar   ControlType = 50014
	ControlSlider      ControlType = 50015
	ControlSpinner     ControlType = 50016
	ControlStatusBar   ControlType = 50017
	ControlTab         ControlType = 50018
	ControlTabItem     ControlType = 50019
	ControlText        ControlType = 50020
	ControlToolBar     ControlType = 50021
	ControlToolTip     ControlType = 50022
	ControlTree        ControlType = 50023
	ControlTreeItem    ControlType = 50024
	ControlCustom      ControlType = 50025
	ControlGroup       ControlType = 50026
	ControlThumb       ControlType = 50027
	ControlDataGrid    ControlType = 50028
	ControlDataItem    ControlType = 50029
	ControlDocument    ControlType = 50030
	ControlSplitButton ControlType = 50031
	ControlWindow      ControlType = 50032
	ControlPane        ControlType = 50033
	ControlHeader      ControlType = 50034
	ControlHeaderItem  ControlType = 50035
	ControlTable       ControlType = 50036
	ControlTitleBar    ControlType = 50037
	ControlSeparator   ControlType = 50038
)

var controlTypeNames = [...]struct {
	id   ControlType
	name string
}{
	{ControlButton, "Button"},
	{ControlCalendar, "Calendar"},
	{ControlCheckBox, "CheckBox"},
	{ControlComboBox, "ComboBox"},
	{ControlEdit, "Edit"},
	{ControlHyperlink, "Hyperlink"},
	{ControlImage, "Image"},
	{ControlListItem, "ListItem"},
	{ControlList, "List"},
	{ControlMenu, "Menu"},
	{ControlMenuBar, "MenuBar"},
	{ControlMenuItem, "MenuItem"},
	{ControlProgressBar, "ProgressBar"},
	{ControlRadioButton, "RadioButton"},
	{ControlScrollBar, "ScrollBar"},
	{ControlSlider, "Slider"},
	{ControlSpinner, "Spinner"},
	{ControlStatusBar, "StatusBar"},
	{ControlTab, "Tab"},
	{ControlTabItem, "TabItem"},
	{ControlText, "Text"},
	{ControlToolBar, "ToolBar"},
	{ControlToolTip, "ToolTip"},
	{ControlTree, "Tree"},
	{ControlTreeItem, "TreeItem"},
	{ControlCustom, "Custom"},
	{ControlGroup, "Group"},
	{ControlThumb, "Thumb"},
	{ControlDataGrid, "DataGrid"},
	{ControlDataItem, "DataItem"},
	{ControlDocument, "Document"},
	{ControlSplitButton, "SplitButton"},
	{ControlWindow, "Window"},
	{ControlPane, "Pane"},
	{ControlHeader, "Header"},
	{ControlHeaderItem, "HeaderItem"},
	{ControlTable, "Table"},
	{ControlTitleBar, "TitleBar"},
	{ControlSeparator, "Separator"},
}

// String returns the programmatic name without the "ControlType." prefix.
// Unknown identifiers render as CT(n).
func (c ControlType) String() string {
	for _, item := range controlTypeNames {
		if item.id == c {
			return item.name
		}
	}
	if c == 0 {
		return ""
	}
	return fmt.Sprintf("CT(%d)", int32(c))
}

// ParseControlType parses a control type name such as "Button" or
// "ControlType.Edit". An empty string returns a zero type, which matches any
// type in a Condition. Matching is case-insensitive.
func ParseControlType(s string) (ControlType, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}
	s = strings.TrimPrefix(s, "ControlType.")
	for _, item := range controlTypeNames {
		if strings.EqualFold(item.name, s) {
			return item.id, nil
		}
	}
	return 0, fmt.Errorf("uia: unknown control type %q", s)
}
