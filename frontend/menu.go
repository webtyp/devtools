//go:build dev

// Package frontend gives an app's development browser build its menu tools: API explorer, Database, and ViewAs.
// Built without -tags dev, Menu returns no tools.
package frontend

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
