package handlers

import (
	"net/http"
	"strconv"
	"strings"
)

func (app *Application) createSnackIdea(w http.ResponseWriter, r *http.Request) {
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
	app.renderSnackIdeas(w)
}

func (app *Application) deleteSnackIdea(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "id invalide", http.StatusBadRequest)
		return
	}
	if err := app.Catalog.DeleteSnackIdea(id); err != nil {
		app.serverError(w, err)
		return
	}
	app.renderSnackIdeas(w)
}

func (app *Application) renderSnackIdeas(w http.ResponseWriter) {
	ideas, err := app.Catalog.ListSnackIdeas()
	if err != nil {
		app.serverError(w, err)
		return
	}
	app.render(w, http.StatusOK, "snack-ideas.tmpl", map[string]any{
		"SnackIdeas": ideas,
	})
}
