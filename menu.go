//go:build dev

package devtools

import (
	"webtyp.com/layout"
	"webtyp.com/layout/apiexplorer"
	appmenu "webtyp.com/layout/app"
	"webtyp.com/layout/schemaview"
)

// Menu is the "Developer tools" group of the menu: API explorer and Database.
//
// Example: browser.Run(config.App, screens.Browser, layoutapp.New(devtools.Menu()))
func Menu() appmenu.Tools {
	registerMemStats()
	return appmenu.Tools{
		Screens: []layout.DevScreen{apiexplorer.Screen(apiexplorer.FromServer()), schemaview.Screen(schemaview.FromServer())},
		ViewAs:  &appmenu.ViewAsConfig{},
	}
}
