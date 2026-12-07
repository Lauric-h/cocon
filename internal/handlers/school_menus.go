package handlers

import (
	"cocon/internal/schoolmenus"
	"net/http"
	"time"
)

type schoolMenusPageData struct {
	Menus       []schoolmenus.Menu
	CurrentMenu *schoolmenus.Menu
	SourceURL   string
	Error       string
}

func (app *Application) schoolMenusPage(w http.ResponseWriter, r *http.Request) {
	menus, err := schoolmenus.Fetch(&http.Client{Timeout: 10 * time.Second}, time.Now())
	data := schoolMenusPageData{Menus: menus, SourceURL: schoolmenus.PageURL}
	if err != nil {
		data.Error = err.Error()
	} else {
		for i := range menus {
			if menus[i].Current {
				data.CurrentMenu = &menus[i]
				break
			}
		}
	}
	app.render(w, http.StatusOK, "school-menus.tmpl", data)
}
