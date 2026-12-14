package page

import (
	"testing"

	"gotest.tools/v3/assert"

	"pkg.rbrt.fr/julien.rbrt.fr/component"
)

func TestExperiencesAreCreditedAsExpected(t *testing.T) {
	assertCredits(t, (&CV{}).experiences(), map[string]string{
		"All in Bits":      "via Yield Enjoyoors B.V.",
		"ATOM Accelerator": "",
		"Binary Builders":  "via Yield Enjoyoors B.V.",
		"Interchain GmbH":  "",
		"Sqills":           "",
		"TRIMM":            "",
		"NNTS":             "",
	})
}

func TestJobTitles(t *testing.T) {
	titles := map[string]string{}
	for _, e := range (&CV{}).experiences() {
		titles[e.Company] = e.JobTitle
	}

	assert.DeepEqual(t, titles, map[string]string{
		"All in Bits":      "Protocol Engineer",
		"ATOM Accelerator": "Technical Oversight",
		"Binary Builders":  "Protocol Engineer",
		"Interchain GmbH":  "DevRel & Protocol Engineer",
		"Sqills":           "Software Engineer",
		"TRIMM":            "Software Developer (Student Job)",
		"NNTS":             "Software Developer (Student Job)",
	})
}

// assertCredits checks that each entry carries the expected company credit, and
// that every credit links to the Yield Enjoyoors website.
func assertCredits(t *testing.T, entries []*component.Experience, want map[string]string) {
	t.Helper()
	credits := make(map[string]string, len(entries))
	for _, e := range entries {
		credits[e.Company] = e.Credit
		if e.Credit == "" {
			assert.Equal(t, e.CreditURL, "", e.Company)
			continue
		}
		assert.Equal(t, e.CreditURL, "https://yieldenjoyoors.com", e.Company)
	}
	assert.DeepEqual(t, credits, want)
}
