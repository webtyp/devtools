//go:build dev

package frontend_test

import (
	"testing"

	devtools "webtyp.com/devtools/frontend"
	"webtyp.com/erd"
	"webtyp.com/router"
)

func TestMenuHasTools(t *testing.T) {
	tools := devtools.Menu()
	if len(tools.Screens) != 2 || tools.Screens[0].Permission != router.ResourceIntrospection || tools.Screens[1].Permission != erd.ResourceSchema {
		t.Errorf("devtools.Menu() gave %d screens, want the explorer (%s) then the diagram (%s)", len(tools.Screens), router.ResourceIntrospection, erd.ResourceSchema)
	}
	if tools.ViewAs == nil {
		t.Errorf("ViewAs tool is nil")
	}
}
