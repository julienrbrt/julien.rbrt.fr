package page

import (
	"testing"
)

func TestProjectsAreCreditedAsExpected(t *testing.T) {
	assertCredits(t, (&CV{}).projects(), map[string]string{
		"Glean.at":     "by Yield Enjoyoors B.V.",
		"Cosmonity":    "",
		"WoningFinder": "",
	})
}
