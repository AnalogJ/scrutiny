package pkg

import "strings"

// AttributeOverride replaces Scrutiny's built-in thresholds for a single SMART attribute on a
// single device, letting a user re-tune an attribute whose observed failure rates do not
// match their hardware.
//
// Thresholds are pointers so that an explicit 0 is distinguishable from "not set" -- for
// most attributes 0 is a meaningful threshold.
type AttributeOverride struct {
	Protocol      string `mapstructure:"protocol"`
	AttributeID   string `mapstructure:"attribute_id"`
	WarnThreshold *int64 `mapstructure:"warn_threshold"`
	FailThreshold *int64 `mapstructure:"fail_threshold"`
}

// AttributeOverrideSet is the set of overrides configured for one device.
type AttributeOverrideSet []AttributeOverride

// Find returns the first override matching the given protocol and attribute id, or nil.
func (s AttributeOverrideSet) Find(protocol string, attributeID string) *AttributeOverride {
	for ndx := range s {
		if !strings.EqualFold(s[ndx].Protocol, protocol) {
			continue
		}
		if s[ndx].AttributeID != attributeID {
			continue
		}
		return &s[ndx]
	}
	return nil
}
