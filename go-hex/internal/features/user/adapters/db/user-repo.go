package db

import (
	"database/sql"

	"github.com/sideDesert/go-hex/internal/features/user/core"
	"github.com/sideDesert/go-hex/internal/infra/db/sqlite"
)

type UserRepositorySQLite struct {
	db *sql.DB
}

func NewUserRepositorySQLite(db *sqlite.SQLiteDB) core.UserRepository {
	return &UserRepositorySQLite{db: db.DB}
}

func (r *UserRepositorySQLite) Save(user core.User) error {
	query := `
        INSERT INTO users (name)
        VALUES (?)
        RETURNING id;
    `
	row := r.db.QueryRow(query, user.Name)

	// SQLite's RETURNING mirrors Postgres
	if err := row.Scan(&user.ID); err != nil {
		return err
	}
	return nil
}

func (r *UserRepositorySQLite) FindByID(id string) (*core.User, error) {
	query := `
        SELECT id, name
        FROM users
        WHERE id = ?;
    `

	row := r.db.QueryRow(query, id)

	user := &core.User{}
	if err := row.Scan(&user.ID, &user.Name); err != nil {
		return nil, err
	}

	return user, nil
}

func (r *UserRepositorySQLite) FindByName(name string) ([]*core.User, error) {
	query := `
        SELECT id, name
        FROM users
        WHERE name = ?;
    `

	rows, err := r.db.Query(query, name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*core.User

	for rows.Next() {
		u := &core.User{}
		if err := rows.Scan(&u.ID, &u.Name); err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return users, nil
}
