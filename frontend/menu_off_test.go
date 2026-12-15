//go:build !dev

package frontend_test

import (
	"testing"

	devtools "webtyp.com/devtools/frontend"
)

func TestMenuEmptyInProduction(t *testing.T) {
	tools := devtools.Menu()
	if len(tools.Screens) != 0 || tools.ViewAs != nil {
		t.Fatalf("devtools.Menu() in production gave %d screens and ViewAs=%v, want none", len(tools.Screens), tools.ViewAs)
	}
}
