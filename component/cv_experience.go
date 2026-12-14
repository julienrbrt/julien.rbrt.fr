package component

import (
	"fmt"
	"time"

	"github.com/hexops/vecty"
	"github.com/hexops/vecty/elem"
	"github.com/hexops/vecty/prop"
)

// Experience represents the component that display the CV experience
type Experience struct {
	vecty.Core
	BeginDate   time.Time
	EndDate     time.Time
	Location    string
	JobTitle    string
	Company     string
	URL         string
	Description string
	// Credit attributes the entry to a company, e.g. "via Yield Enjoyoors B.V.".
	// It is shown in brackets after the company, linked to CreditURL when set.
	Credit    string
	CreditURL string
}

func (w *Experience) Render() vecty.ComponentOrHTML {
	return elem.Span(
		elem.ListItem(
			w.renderDate(),
			vecty.If(w.JobTitle != "", elem.Strong(vecty.Text(w.JobTitle))),
			vecty.If(w.JobTitle == "", elem.Strong(w.renderCompany())),
			vecty.If(w.JobTitle != "", vecty.Text(" at "), w.renderCompany()),
			vecty.If(w.Credit != "", vecty.Text(" ("), renderLink(w.Credit, w.CreditURL), vecty.Text(")")),
			vecty.If(w.JobTitle != "", vecty.Text(fmt.Sprintf(", %s", w.Location))),
			vecty.If(w.JobTitle == "", vecty.Text(fmt.Sprintf(", %s", w.Location))),
		),
		vecty.If(w.Description != "", elem.BlockQuote(vecty.Text(w.Description))),
	)
}

func (w *Experience) renderCompany() vecty.ComponentOrHTML {
	return renderLink(w.Company, w.URL)
}

// renderLink returns name as a link to url, or as plain text when url is empty.
func renderLink(name, url string) vecty.ComponentOrHTML {
	if url == "" {
		return vecty.Text(name)
	}

	return elem.Anchor(
		vecty.Markup(vecty.Class("co")),
		vecty.Markup(prop.Href(url)),
		vecty.Text(name),
	)
}

func (w *Experience) renderDate() *vecty.HTML {
	beginDate := formatDate(w.BeginDate)
	endDate := formatDate(w.EndDate)
	if endDate == "" {
		return elem.Span(
			vecty.Text(fmt.Sprintf("%s - ", beginDate)),
			elem.Emphasis(vecty.Text("Present")),
			vecty.Text(", "),
		)
	}

	return vecty.Text(fmt.Sprintf("%s - %s, ", beginDate, endDate))
}

// formatDate format a time.Time to display only Month and Year
func formatDate(d time.Time) string {
	if d == (time.Time{}) {
		return ""
	}

	// display only three letter of the month
	return fmt.Sprintf("%s %d", d.Month().String()[:3], d.Year())
}
