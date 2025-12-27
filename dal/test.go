package dal

import (
	"context"
)

func (db *DB) GetUsers(ctx context.Context) ([]string, error) {
	stmt := `SELECT title FROM test` // or whatever your column is called
	rows, err := db.Pool.Query(ctx, stmt)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	titles := []string{}
	for rows.Next() {
		var s string
		err = rows.Scan(&s)
		if err != nil {
			return nil, err
		}
		titles = append(titles, s)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}
	return titles, nil
}
