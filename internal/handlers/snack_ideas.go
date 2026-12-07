package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"
)

func (app *Application) createPlannedSnackIdea(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "formulaire invalide", http.StatusBadRequest)
		return
	}

	catalogID := strings.TrimSpace(r.PostForm.Get("catalog_id"))
	weekStart := requestedWeek(r)
	if catalogID != "" {
		id, err := strconv.Atoi(catalogID)
		if err != nil {
			http.Error(w, "id invalide", http.StatusBadRequest)
			return
		}
		if err := app.Catalog.AddPlannedSnackIdeaByID(weekStart, id); err != nil {
			app.serverError(w, err)
			return
		}
	} else {
		name := strings.TrimSpace(r.PostForm.Get("name"))
		if name == "" {
			http.Error(w, "nom requis", http.StatusBadRequest)
			return
		}
		if err := app.Catalog.AddPlannedSnackIdea(weekStart, name); err != nil {
			app.serverError(w, err)
			return
		}
	}
	app.renderPlannedSnackIdeas(w, weekStart)
}

func (app *Application) deletePlannedSnackIdea(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "id invalide", http.StatusBadRequest)
		return
	}
	weekStart := requestedWeek(r)
	if err := app.Catalog.DeletePlannedSnackIdea(weekStart, id); err != nil {
		app.serverError(w, err)
		return
	}
	app.renderPlannedSnackIdeas(w, weekStart)
}

func (app *Application) createCatalogSnackIdea(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "formulaire invalide", http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(r.PostForm.Get("name"))
	if name == "" {
		http.Error(w, "nom requis", http.StatusBadRequest)
		return
	}
	if err := app.Catalog.EnsureSnackIdea(name); err != nil {
		app.serverError(w, err)
		return
	}
	http.Redirect(w, r, "/catalog", http.StatusSeeOther)
}

func (app *Application) renderPlannedSnackIdeas(w http.ResponseWriter, weekStart time.Time) {
	ideas, err := app.Catalog.ListPlannedSnackIdeas(weekStart)
	if err != nil {
		app.serverError(w, err)
		return
	}
	catalogIdeas, err := app.Catalog.ListSnackIdeas()
	if err != nil {
		app.serverError(w, err)
		return
	}
	app.render(w, http.StatusOK, "snack-ideas.tmpl", map[string]any{
		"SnackIdeas":        ideas,
		"CatalogSnackIdeas": catalogIdeas,
		"WeekStart":         weekStart,
	})
}
