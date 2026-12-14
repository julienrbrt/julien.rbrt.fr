package page

import (
	"time"

	"github.com/hexops/vecty"
	"pkg.rbrt.fr/julien.rbrt.fr/component"
)

func (p *CV) renderProjects() *vecty.HTML {
	return renderEntries(p.projects())
}

func (p *CV) projects() []*component.Experience {
	return []*component.Experience{
		{
			BeginDate:   time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC),
			Location:    "Remote",
			Company:     "Glean.at",
			URL:         "https://glean.at",
			Description: "Building Glean.at, a social RSS reader built on the AT Protocol.",
			Credit:      "by " + yieldEnjoyoors,
			CreditURL:   yieldEnjoyoorsURL,
		},
		{
			BeginDate:   time.Date(2023, time.March, 1, 0, 0, 0, 0, time.UTC),
			EndDate:     time.Date(2025, time.December, 1, 0, 0, 0, 0, time.UTC),
			Location:    "Remote",
			Company:     "Cosmonity",
			Description: "(Defunct) Building the Cosmos SDK module registry, one-shot module and app templates.",
		},
		{
			BeginDate:   time.Date(2021, time.January, 1, 0, 0, 0, 0, time.UTC),
			EndDate:     time.Date(2022, time.August, 1, 0, 0, 0, 0, time.UTC),
			Location:    "Netherlands",
			Company:     "WoningFinder",
			Description: "(Defunct) SaaS that automatically reacts to houses from housing corporations in the Netherlands.",
		},
	}
}
