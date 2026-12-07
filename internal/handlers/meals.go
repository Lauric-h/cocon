package handlers

import (
	"cocon/internal/handlers/view"
	"cocon/internal/helpers"
	"cocon/internal/models"
	"net/http"
	"strconv"
	"time"
)

func (app *Application) plannedMeals(w http.ResponseWriter, r *http.Request) {
	weekStart := requestedWeek(r)

	mealsView, err := view.BuildPlannedMeals(app.Meals, weekStart)
	if err != nil {
		app.serverError(w, err)
		return
	}

	groceriesView, err := view.BuildGroceries(app.Groceries)
	if err != nil {
		app.serverError(w, err)
		return
	}

	foods, err := app.Catalog.ListFoods()
	if err != nil {
		app.serverError(w, err)
		return
	}
	groceriesView.Foods = foods

	dishes, err := app.Catalog.ListDishes()
	if err != nil {
		app.serverError(w, err)
		return
	}
	snackIdeas, err := app.Catalog.ListPlannedSnackIdeas(weekStart)
	if err != nil {
		app.serverError(w, err)
		return
	}
	mealsView.SnackIdeas = snackIdeas
	catalogSnackIdeas, err := app.Catalog.ListSnackIdeas()
	if err != nil {
		app.serverError(w, err)
		return
	}
	for day := range mealsView.Days {
		for cell := range mealsView.Days[day].Cells {
			mealsView.Days[day].Cells[cell].Dishes = dishes
		}
	}

	app.render(w, http.StatusOK, "planned_meals.tmpl", map[string]any{
		"WeekStart":         mealsView.WeekStart,
		"Days":              mealsView.Days,
		"Groceries":         groceriesView,
		"SnackIdeas":        mealsView.SnackIdeas,
		"CatalogSnackIdeas": catalogSnackIdeas,
		"WeekNavigation":    buildWeekNavigation("/planned-meals", weekStart),
	})
}

func (app *Application) upsertMeal(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "formulaire invalide", http.StatusBadRequest)
		return
	}

	dateStr := r.PostForm.Get("date")
	mealSlot := models.MealSlot(r.PostForm.Get("meal_slot"))
	dish := helpers.Capitalize(r.PostForm.Get("dish"))
	notes := r.PostForm.Get("notes")

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		http.Error(w, "date invalide", http.StatusBadRequest)
		return
	}

	switch mealSlot {
	case models.MealSlotBreakfast, models.MealSlotNoon, models.MealSlotDinner:
		// valide
	default:
		http.Error(w, "type de repas invalide", http.StatusBadRequest)
		return
	}

	if err := app.Catalog.EnsureDish(dish); err != nil {
		app.serverError(w, err)
		return
	}
	dishes, err := app.Catalog.ListDishes()
	if err != nil {
		app.serverError(w, err)
		return
	}

	if err := app.Meals.Upsert(date, mealSlot, dish, notes); err != nil {
		app.serverError(w, err)
		return
	}

	app.render(w, http.StatusOK, "meal-cell.tmpl", map[string]any{
		"Date":     date,
		"MealSlot": mealSlot,
		"Dish":     dish,
		"Notes":    notes,
		"Dishes":   dishes,
	})
}

func (app *Application) deleteMeal(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "id invalide", http.StatusBadRequest)
		return
	}
	if err := app.Meals.Delete(id); err != nil {
		app.serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusOK)
}
