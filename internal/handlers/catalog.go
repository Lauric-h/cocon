package handlers

import (
	"net/http"
	"strconv"
	"strings"
)

func (app *Application) catalogPage(w http.ResponseWriter, r *http.Request) {
	foods, err := app.Catalog.ListFoods()
	if err != nil {
		app.serverError(w, err)
		return
	}
	dishes, err := app.Catalog.ListDishes()
	if err != nil {
		app.serverError(w, err)
		return
	}
	snackIdeas, err := app.Catalog.ListSnackIdeas()
	if err != nil {
		app.serverError(w, err)
		return
	}

	app.render(w, http.StatusOK, "catalog.tmpl", map[string]any{
		"Foods":      foods,
		"Dishes":     dishes,
		"SnackIdeas": snackIdeas,
	})
}

func (app *Application) createCatalogFood(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "formulaire invalide", http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(r.PostForm.Get("name"))
	if name == "" {
		http.Error(w, "nom requis", http.StatusBadRequest)
		return
	}
	if err := app.Catalog.EnsureFood(name); err != nil {
		app.serverError(w, err)
		return
	}
	http.Redirect(w, r, "/catalog", http.StatusSeeOther)
}

func (app *Application) createCatalogDish(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "formulaire invalide", http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(r.PostForm.Get("name"))
	if name == "" {
		http.Error(w, "nom requis", http.StatusBadRequest)
		return
	}
	if err := app.Catalog.EnsureDish(name); err != nil {
		app.serverError(w, err)
		return
	}
	http.Redirect(w, r, "/catalog", http.StatusSeeOther)
}

func (app *Application) deleteCatalogFood(w http.ResponseWriter, r *http.Request) {
	app.deleteCatalogItem(w, r, app.Catalog.DeleteFood)
}

func (app *Application) deleteCatalogDish(w http.ResponseWriter, r *http.Request) {
	app.deleteCatalogItem(w, r, app.Catalog.DeleteDish)
}

func (app *Application) deleteCatalogSnackIdea(w http.ResponseWriter, r *http.Request) {
	app.deleteCatalogItem(w, r, app.Catalog.DeleteSnackIdea)
}

func (app *Application) deleteCatalogItem(w http.ResponseWriter, r *http.Request, deleteItem func(int) error) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "id invalide", http.StatusBadRequest)
		return
	}
	if err := deleteItem(id); err != nil {
		app.serverError(w, err)
		return
	}
	http.Redirect(w, r, "/catalog", http.StatusSeeOther)
}
