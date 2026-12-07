package store

import (
	"cocon/internal/helpers"
	"cocon/internal/models"
	"database/sql"
	"strings"
	"time"
)

type CatalogStore struct {
	DB *sql.DB
}

func (c *CatalogStore) EnsureFood(name string) error {
	return c.ensure("foods", name)
}

func (c *CatalogStore) DeleteFood(id int) error {
	_, err := c.DB.Exec(`DELETE FROM foods WHERE id = ?`, id)
	return err
}

func (c *CatalogStore) DeleteDish(id int) error {
	_, err := c.DB.Exec(`DELETE FROM dishes WHERE id = ?`, id)
	return err
}

func (c *CatalogStore) EnsureDish(name string) error {
	return c.ensure("dishes", name)
}

func (c *CatalogStore) EnsureSnackIdea(name string) error {
	return c.ensure("snack_ideas", name)
}

func (c *CatalogStore) SeedDefaultSnackIdeas() error {
	var seeded string
	err := c.DB.QueryRow(
		`SELECT value FROM catalog_meta WHERE key = ?`,
		"default_snack_ideas",
	).Scan(&seeded)
	if err == nil {
		return nil
	}
	if err != sql.ErrNoRows {
		return err
	}

	for _, name := range []string{
		"Fruits frais",
		"Compote",
		"Yaourt",
		"Pain et chocolat",
		"Fruits secs",
		"Crêpes",
		"Smoothie",
	} {
		if err := c.EnsureSnackIdea(name); err != nil {
			return err
		}
	}
	_, err = c.DB.Exec(
		`INSERT INTO catalog_meta (key, value) VALUES (?, ?)`,
		"default_snack_ideas", "1",
	)
	return err
}

func (c *CatalogStore) ListFoods() ([]models.Food, error) {
	rows, err := c.DB.Query(`SELECT id, name FROM foods ORDER BY name COLLATE NOCASE ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var foods []models.Food
	for rows.Next() {
		var food models.Food
		if err := rows.Scan(&food.ID, &food.Name); err != nil {
			return nil, err
		}
		foods = append(foods, food)
	}
	return foods, rows.Err()
}

func (c *CatalogStore) ListDishes() ([]models.Dish, error) {
	rows, err := c.DB.Query(`SELECT id, name FROM dishes ORDER BY name COLLATE NOCASE ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dishes []models.Dish
	for rows.Next() {
		var dish models.Dish
		if err := rows.Scan(&dish.ID, &dish.Name); err != nil {
			return nil, err
		}
		dishes = append(dishes, dish)
	}
	return dishes, rows.Err()
}
func (c *CatalogStore) ListSnackIdeas() ([]models.SnackIdea, error) {
	rows, err := c.DB.Query(`SELECT id, name FROM snack_ideas ORDER BY name COLLATE NOCASE ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ideas []models.SnackIdea
	for rows.Next() {
		var idea models.SnackIdea
		if err := rows.Scan(&idea.ID, &idea.Name); err != nil {
			return nil, err
		}
		ideas = append(ideas, idea)
	}
	return ideas, rows.Err()
}

func (c *CatalogStore) AddPlannedSnackIdea(weekStart time.Time, name string) error {
	name = helpers.Capitalize(name)
	if name == "" {
		return nil
	}

	tx, err := c.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(
		`INSERT INTO snack_ideas (name, normalized_name, created_at)
		 VALUES (?, ?, ?)
		 ON CONFLICT(normalized_name) DO NOTHING`,
		name, strings.ToLower(name), time.Now().Format(time.RFC3339),
	)
	if err != nil {
		return err
	}

	var snackIdeaID int
	if err := tx.QueryRow(
		`SELECT id FROM snack_ideas WHERE normalized_name = ?`,
		strings.ToLower(name),
	).Scan(&snackIdeaID); err != nil {
		return err
	}
	if _, err := tx.Exec(
		`INSERT OR IGNORE INTO planned_snack_ideas (week_start, snack_idea_id) VALUES (?, ?)`,
		weekStart.Format("2006-01-02"), snackIdeaID,
	); err != nil {
		return err
	}
	return tx.Commit()
}

func (c *CatalogStore) ListPlannedSnackIdeas(weekStart time.Time) ([]models.SnackIdea, error) {
	rows, err := c.DB.Query(`
		SELECT s.id, s.name
		FROM planned_snack_ideas p
		JOIN snack_ideas s ON s.id = p.snack_idea_id
		WHERE p.week_start = ?
		ORDER BY s.name COLLATE NOCASE ASC
	`, weekStart.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ideas []models.SnackIdea
	for rows.Next() {
		var idea models.SnackIdea
		if err := rows.Scan(&idea.ID, &idea.Name); err != nil {
			return nil, err
		}
		ideas = append(ideas, idea)
	}
	return ideas, rows.Err()
}

func (c *CatalogStore) DeletePlannedSnackIdea(weekStart time.Time, id int) error {
	_, err := c.DB.Exec(
		`DELETE FROM planned_snack_ideas WHERE week_start = ? AND snack_idea_id = ?`,
		weekStart.Format("2006-01-02"), id,
	)
	return err
}

func (c *CatalogStore) AddPlannedSnackIdeaByID(weekStart time.Time, id int) error {
	_, err := c.DB.Exec(`
		INSERT OR IGNORE INTO planned_snack_ideas (week_start, snack_idea_id)
		SELECT ?, id FROM snack_ideas WHERE id = ?
	`, weekStart.Format("2006-01-02"), id)
	return err
}

func (c *CatalogStore) DeleteSnackIdea(id int) error {
	_, err := c.DB.Exec(`DELETE FROM snack_ideas WHERE id = ?`, id)
	return err
}

func (c *CatalogStore) ensure(table, name string) error {
	name = helpers.Capitalize(name)
	if name == "" {
		return nil
	}
	_, err := c.DB.Exec(
		`INSERT INTO `+table+` (name, normalized_name, created_at)
		 VALUES (?, ?, ?)
		 ON CONFLICT(normalized_name) DO NOTHING`,
		name, strings.ToLower(name), time.Now().Format(time.RFC3339),
	)
	return err
}
