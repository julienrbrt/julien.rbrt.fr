package page

import (
	"time"

	"github.com/hexops/vecty"
	"pkg.rbrt.fr/julien.rbrt.fr/component"
)

func (p *CV) renderExperience() *vecty.HTML {
	return renderEntries(p.experiences())
}

func (p *CV) experiences() []*component.Experience {
	return []*component.Experience{
		{
			BeginDate:   time.Date(2023, time.September, 1, 0, 0, 0, 0, time.UTC),
			Location:    "Remote",
			JobTitle:    "Protocol Engineer",
			Company:     "All in Bits",
			URL:         "https://allinbits.com",
			Description: "Protocol Engineer on AtomOne Hub, a blockchain using the Cosmos SDK. Contributing to Gno, the deterministic Go VM. Working on Ignite (CLI, Apps,...) for improving DevX of Cosmos SDK users.",
			Credit:      "via " + yieldEnjoyoors,
			CreditURL:   yieldEnjoyoorsURL,
		},
		{
			BeginDate:   time.Date(2023, time.April, 1, 0, 0, 0, 0, time.UTC),
			EndDate:     time.Date(2023, time.November, 1, 0, 0, 0, 0, time.UTC),
			Location:    "Remote",
			JobTitle:    "Technical Oversight",
			Company:     "ATOM Accelerator",
			Description: "Technical Due Diligence Coordinator during the 1st mandate of AADAO (ATOM Accelerator DAO).",
		},
		{
			BeginDate:   time.Date(2023, time.January, 1, 0, 0, 0, 0, time.UTC),
			EndDate:     time.Date(2026, time.July, 1, 0, 0, 0, 0, time.UTC),
			Location:    "Remote",
			JobTitle:    "Protocol Engineer",
			Company:     "Binary Builders",
			URL:         "https://binary.builders",
			Description: "Protocol Engineer at Interchain GmbH's spin-off, Binary Builders. Worked on the Evolve Stack (a performant rollup framework using Celestia as DA.) from mid-2025. Prior to that (2023-mid-2025), core maintainer of the Cosmos SDK (the most widely adopted blockchain framework).",
			Credit:      "via " + yieldEnjoyoors,
			CreditURL:   yieldEnjoyoorsURL,
		},
		{
			BeginDate:   time.Date(2022, time.March, 1, 0, 0, 0, 0, time.UTC),
			EndDate:     time.Date(2022, time.December, 1, 0, 0, 0, 0, time.UTC),
			Location:    "Remote",
			JobTitle:    "DevRel & Protocol Engineer",
			Company:     "Interchain GmbH",
			URL:         "https://interchain.io",
			Description: "Core maintainer of the Cosmos SDK (the most widely adopted blockchain framework). Split my time doing core protocol development and DevX / developer relations for onboarding new chains.",
		},
		{
			BeginDate:   time.Date(2020, time.August, 1, 0, 0, 0, 0, time.UTC),
			EndDate:     time.Date(2022, time.March, 1, 0, 0, 0, 0, time.UTC),
			Location:    "Enschede, Netherlands",
			JobTitle:    "Software Engineer",
			Company:     "Sqills",
			URL:         "https://sqills.com",
			Description: "Go Backend Engineer. Worked on S3 Passenger. Leading SaaS for railway systems in Europe.",
		},
		{
			BeginDate: time.Date(2019, time.June, 1, 0, 0, 0, 0, time.UTC),
			EndDate:   time.Date(2020, time.August, 1, 0, 0, 0, 0, time.UTC),
			Location:  "Enschede, Netherlands",
			JobTitle:  "Software Developer (Student Job)",
			Company:   "TRIMM",
			Description: `Backend Developer for Enterprise Software.
						Worked on backend (Java, PHP, Go) for companies like Signify and developed mobile applications using Flutter.`,
		},
		{
			BeginDate:   time.Date(2018, time.November, 1, 0, 0, 0, 0, time.UTC),
			EndDate:     time.Date(2019, time.December, 1, 0, 0, 0, 0, time.UTC),
			Location:    "Enschede, Netherlands",
			JobTitle:    "Software Developer (Student Job)",
			Company:     "NNTS",
			Description: `Go Backend Developer and Flutter Application Developer.`,
		},
	}
}
