package page

import (
	"github.com/hexops/vecty"
	"github.com/hexops/vecty/elem"

	"pkg.rbrt.fr/julien.rbrt.fr/component"
)

// YieldEnjoyoors is my consulting company. Client work is done through it and it
// backs his own products.
const (
	yieldEnjoyoors    = "Yield Enjoyoors B.V."
	yieldEnjoyoorsURL = "https://yieldenjoyoors.com"
)

// CV is the CV page.
type CV struct {
	vecty.Core
}

// Render implements the vecty.Component interface.
func (p *CV) Render() vecty.ComponentOrHTML {
	return elem.Div(
		&component.Header{Title: "Julien Robert"},
		elem.Section(
			vecty.Markup(vecty.Class("main")),
			// Experience section
			&component.Title{Title: "Experience"},
			p.renderExperience(),
			// Projects section
			&component.Title{Title: "Projects"},
			p.renderProjects(),
			// Skills section
			&component.Title{Title: "Skills"},
			p.renderSkills(),
			// Education section
			&component.Title{Title: "Education"},
			p.renderEducation(),
			// Talks section
			&component.Title{Title: "Talks"},
			p.renderTalks(),
			// Certifications section
			&component.Title{Title: "Certifications"},
			p.renderCertification(),
		),
		&component.Footer{},
	)
}

// renderEntries lists the given entries as a CV section.
func renderEntries(entries []*component.Experience) *vecty.HTML {
	items := make([]vecty.MarkupOrChild, 0, len(entries))
	for _, e := range entries {
		items = append(items, e)
	}

	return elem.Span(
		vecty.Markup(vecty.Class("cv-entry")),
		elem.UnorderedList(items...),
	)
}
