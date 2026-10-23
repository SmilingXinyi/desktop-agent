package uia

// condPlan is how a Condition is split between a UI Automation condition and
// a filter applied in this process. Substring name matches cannot be expressed
// with the PropertyConditionFlags values in the Windows 7 client interface.
type condPlan struct {
	UseTrue  bool
	Name     string
	Control  ControlType
	PostName string
}

func planCondition(c Condition) condPlan {
	var p condPlan
	if c.ControlType != 0 {
		p.Control = c.ControlType
	}
	if c.Name != "" {
		if c.Exact {
			p.Name = c.Name
		} else {
			p.PostName = c.Name
		}
	}
	p.UseTrue = p.Name == "" && p.Control == 0
	return p
}
