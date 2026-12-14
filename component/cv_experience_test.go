package component

import (
	"testing"
	"time"

	"gotest.tools/v3/assert"
)

func TestExperienceRender(t *testing.T) {
	tests := []struct {
		name  string
		entry Experience
	}{
		{
			name: "job credited to a linked company",
			entry: Experience{
				BeginDate: time.Date(2023, time.September, 1, 0, 0, 0, 0, time.UTC),
				JobTitle:  "Engineer",
				Company:   "Client",
				URL:       "https://client.example",
				Credit:    "via Firm",
				CreditURL: "https://firm.example",
				Location:  "Remote",
			},
		},
		{
			name: "job credited to an unlinked company",
			entry: Experience{
				BeginDate: time.Date(2023, time.January, 1, 0, 0, 0, 0, time.UTC),
				EndDate:   time.Date(2026, time.July, 1, 0, 0, 0, 0, time.UTC),
				JobTitle:  "Engineer",
				Company:   "Client",
				Credit:    "via Firm",
				Location:  "Remote",
			},
		},
		{
			name: "project by a linked company",
			entry: Experience{
				BeginDate:   time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC),
				Company:     "Product",
				URL:         "https://product.example",
				Credit:      "by Firm",
				CreditURL:   "https://firm.example",
				Location:    "Remote",
				Description: "Building the product.",
			},
		},
		{
			name: "job without credit",
			entry: Experience{
				BeginDate: time.Date(2022, time.March, 1, 0, 0, 0, 0, time.UTC),
				EndDate:   time.Date(2022, time.December, 1, 0, 0, 0, 0, time.UTC),
				JobTitle:  "Engineer",
				Company:   "Employer",
				URL:       "https://employer.example",
				Location:  "Enschede, Netherlands",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Assert(t, tc.entry.Render() != nil)
		})
	}
}
