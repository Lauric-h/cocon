package store

import (
	"path/filepath"
	"testing"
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
