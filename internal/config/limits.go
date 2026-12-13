package config

import (
	"fmt"
	"sort"
)

// validateNonNegative checks that a set of timeout/count settings are not negative.
//
// Zero is valid: in these fields it means "use the default" or "disabled" (see
// each field's comment). A negative value can only be a typo (some libraries
// treat -1 as "unlimited", but this one does not), so fail instead of starting
// with an ambiguous value. Fields are checked in sorted order so the same
// config always reports the same error.
func validateNonNegative(values map[string]int) error {
	names := make([]string, 0, len(values))
	for name := range values {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		if values[name] < 0 {
			return fmt.Errorf("%s must not be negative (got %d)", name, values[name])
		}
	}
	return nil
}
