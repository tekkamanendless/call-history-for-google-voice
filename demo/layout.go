package demo

import (
	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/router"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Layout struct {
	app.Compo
	router.RouterViewComponent
}

func (c *Layout) Render() app.UI {
	return blazar.MainLayout().
		HeadlineText("Call History for Google Voice").
		Body(c.RouterView())
}
