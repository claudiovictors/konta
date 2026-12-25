package utils

import (
	"context"
	"database/sql"

	"github.com/claudiovictorsd/konta/src/models"
)

func LoadCategories(db *sql.DB, ctx context.Context) ([]models.Category, error) {
	rows, err := db.QueryContext(ctx, "SELECT id, name, type FROM categories ORDER BY type, name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make([]models.Category, 0)
	for rows.Next() {
		var category models.Category
		if err := rows.Scan(&category.ID, &category.Name, &category.Type); err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return categories, nil
}
