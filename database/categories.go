package database

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func GetCategories() ([]Category, error) {
	rows, err := DB.Query(`
	SELECT *
	FROM categories
	ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := []Category{}
	for rows.Next() {
		var category Category

		if err := rows.Scan(&category.ID, &category.Name); err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return categories, nil

}
