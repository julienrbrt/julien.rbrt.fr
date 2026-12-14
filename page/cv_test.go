package page

import (
	"testing"

	"gotest.tools/v3/assert"

	"pkg.rbrt.fr/julien.rbrt.fr/component"
)

// entrySections are the CV sections that render as entry lists.
var entrySections = []struct {
	name    string
	entries func() []*component.Experience
}{
	{name: "experiences", entries: (&CV{}).experiences},
	{name: "projects", entries: (&CV{}).projects},
}

func TestRenderEntries(t *testing.T) {
	for _, s := range entrySections {
		t.Run(s.name, func(t *testing.T) {
			assert.Assert(t, renderEntries(s.entries()) != nil)
		})
	}

	t.Run("none", func(t *testing.T) {
		assert.Assert(t, renderEntries(nil) != nil)
	})
}

func TestEntriesAreNewestFirst(t *testing.T) {
	for _, s := range entrySections {
		t.Run(s.name, func(t *testing.T) {
			entries := s.entries()
			for i := 1; i < len(entries); i++ {
				prev, cur := entries[i-1], entries[i]
				assert.Assert(t, !prev.BeginDate.Before(cur.BeginDate),
					"%s (%s) is listed before %s (%s)",
					prev.Company, prev.BeginDate.Format("Jan 2006"),
					cur.Company, cur.BeginDate.Format("Jan 2006"))
			}
		})
	}
}
