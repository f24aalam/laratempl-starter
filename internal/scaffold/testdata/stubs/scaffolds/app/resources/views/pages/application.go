package pages

import (
	"app/resources/views/components/navigation"
	"app/resources/views/components/ui/icon"
	"app/resources/views/layouts"
)

func appLayout(title string, crumbs []navigation.Crumb) layouts.AppProps {
	return layouts.AppProps{
		Title:     title + " · LaraTempl",
		HomeRoute: "dashboard",
		Nav: []navigation.Group{{
			Label: "Application",
			Items: []navigation.Item{
				{Label: "Dashboard", Route: "dashboard", Icon: icon.LayoutDashboard},
				{
					Label: "Settings",
					Route: "profile.edit",
					Match: []string{"profile.*", "password.edit", "appearance.edit"},
					Icon:  icon.Settings,
				},
			},
		}},
		Crumbs: crumbs,
	}
}
