package handlers

import (
	"bytes"
	"cocon/internal/calendar"
	"cocon/internal/store"
	"html/template"
	"log"
	"net/http"
)

type Application struct {
	Meals     *store.MealStore
	Groceries *store.GroceryStore
	Catalog   *store.CatalogStore
	Calendar  *calendar.Client
	Templates *template.Template
}

func (app *Application) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.Handle("GET /static/", http.StripPrefix("/static", http.FileServer(http.Dir("./ui/static/"))))

	mux.HandleFunc("GET /{$}", app.dashboardPage)
	mux.HandleFunc("GET /weekly-summary.pdf", app.downloadWeeklySummary)

	mux.HandleFunc("GET /planned-meals", app.plannedMeals)
	mux.HandleFunc("GET /trevor-menus", app.schoolMenusPage)
	mux.HandleFunc("GET /catalog", app.catalogPage)
	mux.HandleFunc("POST /catalog/foods", app.createCatalogFood)
	mux.HandleFunc("POST /catalog/foods/{id}/delete", app.deleteCatalogFood)
	mux.HandleFunc("POST /catalog/dishes", app.createCatalogDish)
	mux.HandleFunc("POST /catalog/dishes/{id}/delete", app.deleteCatalogDish)
	mux.HandleFunc("POST /catalog/snack-ideas/{id}/delete", app.deleteCatalogSnackIdea)
	mux.HandleFunc("POST /meals", app.upsertMeal)
	mux.HandleFunc("POST /planned-snack-ideas/{id}/delete", app.deletePlannedSnackIdea)
	mux.HandleFunc("POST /planned-snack-ideas", app.createPlannedSnackIdea)
	mux.HandleFunc("POST /catalog/snack-ideas", app.createCatalogSnackIdea)
	mux.HandleFunc("GET /groceries.pdf", app.downloadGroceriesPDF)
	mux.HandleFunc("POST /groceries", app.createGrocery)
	mux.HandleFunc("POST /groceries/{id}/toggle", app.toggleGrocery)
	mux.HandleFunc("POST /groceries/{id}/delete", app.deleteGrocery)
	mux.HandleFunc("POST /groceries/clear-checked", app.clearCheckedGroceries)

	return mux
}

func (app *Application) serverError(w http.ResponseWriter, err error) {
	log.Println(err)
	http.Error(w, "Erreur serveur", http.StatusInternalServerError)
}

func (app *Application) render(w http.ResponseWriter, status int, name string, data any) {
	var body bytes.Buffer
	if err := app.Templates.ExecuteTemplate(&body, name, data); err != nil {
		log.Println(err)
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(body.Bytes())
}
