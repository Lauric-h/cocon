package store

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestCatalogStoreDeduplicatesNames(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "catalog.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	catalog := &CatalogStore{DB: db}
	if err := catalog.EnsureFood(" Pommes "); err != nil {
		t.Fatal(err)
	}
	if err := catalog.EnsureFood("pommes"); err != nil {
		t.Fatal(err)
	}
	foods, err := catalog.ListFoods()
	if err != nil {
		t.Fatal(err)
	}
	if len(foods) != 1 || foods[0].Name != "Pommes" {
		t.Fatalf("unexpected foods: %#v", foods)
	}
	if err := catalog.DeleteFood(foods[0].ID); err != nil {
		t.Fatal(err)
	}
	foods, err = catalog.ListFoods()
	if err != nil {
		t.Fatal(err)
	}
	if len(foods) != 0 {
		t.Fatalf("food not deleted: %#v", foods)
	}

	if err := catalog.EnsureDish("Pâtes carbonara"); err != nil {
		t.Fatal(err)
	}
	dishes, err := catalog.ListDishes()
	if err != nil {
		t.Fatal(err)
	}
	if len(dishes) != 1 || dishes[0].Name != "Pâtes carbonara" {
		t.Fatalf("unexpected dishes: %#v", dishes)
	}
	if err := catalog.DeleteDish(dishes[0].ID); err != nil {
		t.Fatal(err)
	}
	dishes, err = catalog.ListDishes()
	if err != nil {
		t.Fatal(err)
	}
	if len(dishes) != 0 {
		t.Fatalf("dish not deleted: %#v", dishes)
	}

	if err := catalog.EnsureSnackIdea("Goûter maison"); err != nil {
		t.Fatal(err)
	}
	ideas, err := catalog.ListSnackIdeas()
	if err != nil {
		t.Fatal(err)
	}
	if len(ideas) != 1 || ideas[0].Name != "Goûter maison" {
		t.Fatalf("unexpected snack ideas: %#v", ideas)
	}
	if err := catalog.DeleteSnackIdea(ideas[0].ID); err != nil {
		t.Fatal(err)
	}
	ideas, err = catalog.ListSnackIdeas()
	if err != nil {
		t.Fatal(err)
	}
	if len(ideas) != 0 {
		t.Fatalf("snack idea not deleted: %#v", ideas)
	}
}

func TestPlannedSnackIdeasStaySeparateFromCatalog(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "planned-snacks.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	catalog := &CatalogStore{DB: db}
	weekOne := time.Date(2026, time.December, 7, 0, 0, 0, 0, time.Local)
	weekTwo := weekOne.AddDate(0, 0, 7)

	if err := catalog.AddPlannedSnackIdea(weekOne, " Compote "); err != nil {
		t.Fatal(err)
	}
	if err := catalog.AddPlannedSnackIdea(weekOne, "compote"); err != nil {
		t.Fatal(err)
	}
	ideas, err := catalog.ListPlannedSnackIdeas(weekOne)
	if err != nil {
		t.Fatal(err)
	}
	if len(ideas) != 1 || ideas[0].Name != "Compote" {
		t.Fatalf("unexpected week one ideas: %#v", ideas)
	}

	if err := catalog.AddPlannedSnackIdea(weekOne, "Banane"); err != nil {
		t.Fatal(err)
	}
	catalogIdeas, err := catalog.ListSnackIdeas()
	if err != nil {
		t.Fatal(err)
	}
	if len(catalogIdeas) != 2 {
		t.Fatalf("unexpected catalog ideas: %#v", catalogIdeas)
	}

	if err := catalog.DeletePlannedSnackIdea(weekOne, ideas[0].ID); err != nil {
		t.Fatal(err)
	}
	ideas, err = catalog.ListPlannedSnackIdeas(weekOne)
	if err != nil {
		t.Fatal(err)
	}
	if len(ideas) != 1 || ideas[0].Name != "Banane" {
		t.Fatalf("planning deletion removed wrong ideas: %#v", ideas)
	}
	catalogIdeas, err = catalog.ListSnackIdeas()
	if err != nil {
		t.Fatal(err)
	}
	if len(catalogIdeas) != 2 {
		t.Fatalf("planning deletion changed catalog: %#v", catalogIdeas)
	}

	if err := catalog.DeleteSnackIdea(ideas[0].ID); err != nil {
		t.Fatal(err)
	}
	ideas, err = catalog.ListPlannedSnackIdeas(weekOne)
	if err != nil {
		t.Fatal(err)
	}
	if len(ideas) != 0 {
		t.Fatalf("catalog deletion kept planning idea: %#v", ideas)
	}

	if err := catalog.AddPlannedSnackIdea(weekTwo, "Compote"); err != nil {
		t.Fatal(err)
	}
	ideas, err = catalog.ListPlannedSnackIdeas(weekOne)
	if err != nil {
		t.Fatal(err)
	}
	if len(ideas) != 0 {
		t.Fatalf("week ideas leaked across weeks: %#v", ideas)
	}
	ideas, err = catalog.ListPlannedSnackIdeas(weekTwo)
	if err != nil {
		t.Fatal(err)
	}
	if len(ideas) != 1 || ideas[0].Name != "Compote" {
		t.Fatalf("unexpected week two ideas: %#v", ideas)
	}
}

func TestCatalogListsAlphabetically(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "catalog-order.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	catalog := &CatalogStore{DB: db}
	for _, name := range []string{"Zèbre", "abricot", "Compote"} {
		if err := catalog.EnsureFood(name); err != nil {
			t.Fatal(err)
		}
	}
	foods, err := catalog.ListFoods()
	if err != nil {
		t.Fatal(err)
	}
	if got := []string{foods[0].Name, foods[1].Name, foods[2].Name}; !reflect.DeepEqual(got, []string{"Abricot", "Compote", "Zèbre"}) {
		t.Fatalf("unexpected food order: %#v", got)
	}
	for _, name := range []string{"Zèbre", "abricot", "Compote"} {
		if err := catalog.EnsureDish(name); err != nil {
			t.Fatal(err)
		}
	}
	dishes, err := catalog.ListDishes()
	if err != nil {
		t.Fatal(err)
	}
	if got := []string{dishes[0].Name, dishes[1].Name, dishes[2].Name}; !reflect.DeepEqual(got, []string{"Abricot", "Compote", "Zèbre"}) {
		t.Fatalf("unexpected dish order: %#v", got)
	}
	for _, name := range []string{"Yaourt", "abricot", "Compote"} {
		if err := catalog.EnsureSnackIdea(name); err != nil {
			t.Fatal(err)
		}
	}
	ideas, err := catalog.ListSnackIdeas()
	if err != nil {
		t.Fatal(err)
	}
	got := make([]string, len(ideas))
	for i, idea := range ideas {
		got[i] = idea.Name
	}
	if want := []string{"Abricot", "Compote", "Yaourt"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected snack order: got %#v want %#v", got, want)
	}
}
