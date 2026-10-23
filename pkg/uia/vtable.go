package uia

// Vtable method order for the UI Automation client interfaces.
//
// Source: Windows SDK 7.1 UIAutomationClient.h. Each list is the COM vtable,
// starting with IUnknown. Slot N is methods[N]. The base interfaces are
// immutable; methods added in later Windows versions live on IUIAutomation2,
// IUIAutomationElement2, and so on, and do not shift these slots.
//
// Call sites look methods up by name (see slot). The numeric checks live in
// vtable_test.go so a reordering fails the build on every OS, not only on a
// Windows machine that can actually invoke UI Automation.

func slot(methods []string, name string) int {
	for i, m := range methods {
		if m == name {
			return i
		}
	}
	panic("uia: vtable method not found: " + name)
}

// methodsAutomation is IUIAutomation.
var methodsAutomation = []string{
	"QueryInterface",
	"AddRef",
	"Release",
	"CompareElements",
	"CompareRuntimeIds",
	"GetRootElement",
	"ElementFromHandle",
	"ElementFromPoint",
	"GetFocusedElement",
	"GetRootElementBuildCache",
	"ElementFromHandleBuildCache",
	"ElementFromPointBuildCache",
	"GetFocusedElementBuildCache",
	"CreateTreeWalker",
	"get_ControlViewWalker",
	"get_ContentViewWalker",
	"get_RawViewWalker",
	"get_RawViewCondition",
	"get_ControlViewCondition",
	"get_ContentViewCondition",
	"CreateCacheRequest",
	"CreateTrueCondition",
	"CreateFalseCondition",
	"CreatePropertyCondition",
	"CreatePropertyConditionEx",
	"CreateAndCondition",
	"CreateAndConditionFromArray",
	"CreateAndConditionFromNativeArray",
	"CreateOrCondition",
	"CreateOrConditionFromArray",
	"CreateOrConditionFromNativeArray",
	"CreateNotCondition",
	"AddAutomationEventHandler",
	"RemoveAutomationEventHandler",
	"AddPropertyChangedEventHandlerNativeArray",
	"AddPropertyChangedEventHandler",
	"RemovePropertyChangedEventHandler",
	"AddStructureChangedEventHandler",
	"RemoveStructureChangedEventHandler",
	"AddFocusChangedEventHandler",
	"RemoveFocusChangedEventHandler",
	"RemoveAllEventHandlers",
	"IntNativeArrayToSafeArray",
	"IntSafeArrayToNativeArray",
	"RectToVariant",
	"VariantToRect",
	"SafeArrayToRectNativeArray",
	"CreateProxyFactoryEntry",
	"get_ProxyFactoryMapping",
	"GetPropertyProgrammaticName",
	"GetPatternProgrammaticName",
	"PollForPotentialSupportedPatterns",
	"PollForPotentialSupportedProperties",
	"CheckNotSupported",
	"get_ReservedNotSupportedValue",
	"get_ReservedMixedAttributeValue",
	"ElementFromIAccessible",
	"ElementFromIAccessibleBuildCache",
}

// methodsElement is IUIAutomationElement.
var methodsElement = []string{
	"QueryInterface",
	"AddRef",
	"Release",
	"SetFocus",
	"GetRuntimeId",
	"FindFirst",
	"FindAll",
	"FindFirstBuildCache",
	"FindAllBuildCache",
	"BuildUpdatedCache",
	"GetCurrentPropertyValue",
	"GetCurrentPropertyValueEx",
	"GetCachedPropertyValue",
	"GetCachedPropertyValueEx",
	"GetCurrentPatternAs",
	"GetCachedPatternAs",
	"GetCurrentPattern",
	"GetCachedPattern",
	"GetCachedParent",
	"GetCachedChildren",
	"get_CurrentProcessId",
	"get_CurrentControlType",
	"get_CurrentLocalizedControlType",
	"get_CurrentName",
	"get_CurrentAcceleratorKey",
	"get_CurrentAccessKey",
	"get_CurrentHasKeyboardFocus",
	"get_CurrentIsKeyboardFocusable",
	"get_CurrentIsEnabled",
	"get_CurrentAutomationId",
	"get_CurrentClassName",
	"get_CurrentHelpText",
	"get_CurrentCulture",
	"get_CurrentIsControlElement",
	"get_CurrentIsContentElement",
	"get_CurrentIsPassword",
	"get_CurrentNativeWindowHandle",
	"get_CurrentItemType",
	"get_CurrentIsOffscreen",
	"get_CurrentOrientation",
	"get_CurrentFrameworkId",
	"get_CurrentIsRequiredForForm",
	"get_CurrentItemStatus",
	"get_CurrentBoundingRectangle",
	"get_CurrentLabeledBy",
	"get_CurrentAriaRole",
	"get_CurrentAriaProperties",
	"get_CurrentIsDataValidForForm",
	"get_CurrentControllerFor",
	"get_CurrentDescribedBy",
	"get_CurrentFlowsTo",
	"get_CurrentProviderDescription",
	"get_CachedProcessId",
	"get_CachedControlType",
	"get_CachedLocalizedControlType",
	"get_CachedName",
	"get_CachedAcceleratorKey",
	"get_CachedAccessKey",
	"get_CachedHasKeyboardFocus",
	"get_CachedIsKeyboardFocusable",
	"get_CachedIsEnabled",
	"get_CachedAutomationId",
	"get_CachedClassName",
	"get_CachedHelpText",
	"get_CachedCulture",
	"get_CachedIsControlElement",
	"get_CachedIsContentElement",
	"get_CachedIsPassword",
	"get_CachedNativeWindowHandle",
	"get_CachedItemType",
	"get_CachedIsOffscreen",
	"get_CachedOrientation",
	"get_CachedFrameworkId",
	"get_CachedIsRequiredForForm",
	"get_CachedItemStatus",
	"get_CachedBoundingRectangle",
	"get_CachedLabeledBy",
	"get_CachedAriaRole",
	"get_CachedAriaProperties",
	"get_CachedIsDataValidForForm",
	"get_CachedControllerFor",
	"get_CachedDescribedBy",
	"get_CachedFlowsTo",
	"get_CachedProviderDescription",
	"GetClickablePoint",
}

// methodsWalker is IUIAutomationTreeWalker.
var methodsWalker = []string{
	"QueryInterface",
	"AddRef",
	"Release",
	"GetParentElement",
	"GetFirstChildElement",
	"GetLastChildElement",
	"GetNextSiblingElement",
	"GetPreviousSiblingElement",
	"NormalizeElement",
	"GetParentElementBuildCache",
	"GetFirstChildElementBuildCache",
	"GetLastChildElementBuildCache",
	"GetNextSiblingElementBuildCache",
	"GetPreviousSiblingElementBuildCache",
	"NormalizeElementBuildCache",
	"get_Condition",
}

// methodsArray is IUIAutomationElementArray.
var methodsArray = []string{
	"QueryInterface",
	"AddRef",
	"Release",
	"get_Length",
	"GetElement",
}

// methodsInvoke is IUIAutomationInvokePattern.
var methodsInvoke = []string{
	"QueryInterface",
	"AddRef",
	"Release",
	"Invoke",
}

// methodsValue is IUIAutomationValuePattern.
var methodsValue = []string{
	"QueryInterface",
	"AddRef",
	"Release",
	"SetValue",
	"get_CurrentValue",
	"get_CurrentIsReadOnly",
	"get_CachedValue",
	"get_CachedIsReadOnly",
}

var (
	slotCompareElements            = slot(methodsAutomation, "CompareElements")
	slotGetRootElement             = slot(methodsAutomation, "GetRootElement")
	slotElementFromHandle          = slot(methodsAutomation, "ElementFromHandle")
	slotElementFromPoint           = slot(methodsAutomation, "ElementFromPoint")
	slotRawViewWalker              = slot(methodsAutomation, "get_RawViewWalker")
	slotControlViewWalker          = slot(methodsAutomation, "get_ControlViewWalker")
	slotCreateTrueCondition        = slot(methodsAutomation, "CreateTrueCondition")
	slotCreatePropertyCondition    = slot(methodsAutomation, "CreatePropertyCondition")
	slotCreateAndCondition         = slot(methodsAutomation, "CreateAndCondition")
	slotGetRuntimeId               = slot(methodsElement, "GetRuntimeId")
	slotFindFirst                  = slot(methodsElement, "FindFirst")
	slotFindAll                    = slot(methodsElement, "FindAll")
	slotGetCurrentPatternAs        = slot(methodsElement, "GetCurrentPatternAs")
	slotCurrentProcessID           = slot(methodsElement, "get_CurrentProcessId")
	slotCurrentControlType         = slot(methodsElement, "get_CurrentControlType")
	slotCurrentName                = slot(methodsElement, "get_CurrentName")
	slotCurrentIsKeyboardFocusable = slot(methodsElement, "get_CurrentIsKeyboardFocusable")
	slotCurrentIsEnabled           = slot(methodsElement, "get_CurrentIsEnabled")
	slotCurrentAutomationID        = slot(methodsElement, "get_CurrentAutomationId")
	slotCurrentClassName           = slot(methodsElement, "get_CurrentClassName")
	slotCurrentHelpText            = slot(methodsElement, "get_CurrentHelpText")
	slotCurrentNativeWindowHandle  = slot(methodsElement, "get_CurrentNativeWindowHandle")
	slotCurrentIsOffscreen         = slot(methodsElement, "get_CurrentIsOffscreen")
	slotCurrentFrameworkID         = slot(methodsElement, "get_CurrentFrameworkId")
	slotCurrentBoundingRectangle   = slot(methodsElement, "get_CurrentBoundingRectangle")
	slotWalkerParent               = slot(methodsWalker, "GetParentElement")
	slotWalkerFirstChild           = slot(methodsWalker, "GetFirstChildElement")
	slotWalkerNextSibling          = slot(methodsWalker, "GetNextSiblingElement")
	slotArrayLength                = slot(methodsArray, "get_Length")
	slotArrayGetElement            = slot(methodsArray, "GetElement")
	slotInvoke                     = slot(methodsInvoke, "Invoke")
	slotValueSetValue              = slot(methodsValue, "SetValue")
	slotValueCurrentValue          = slot(methodsValue, "get_CurrentValue")
)
