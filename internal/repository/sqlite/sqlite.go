package sqlite

import (
	"database/sql"
	"fmt"
	"note_cli/internal/domain"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

func Init(path string) (*Store, error) {

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	r := &Store{db: db}
	if err := r.migrate(); err != nil {
		return nil, err
	}
	return r, nil
}

func (r *Store) migrate() error {
	query := `
	CREATE TABLE IF NOT EXISTS notes (
		id INTEGER NOT NULL PRIMARY KEY,
		title TEXT NOT NULL,
		body TEXT NOT NULL,
		created_at DATETIME NOT NULL
	);
	`
	_, err := r.db.Exec(query)
	return err
}

func (s Store) GetAll() ([]domain.Note, error) {

	rows, err := s.db.Query(`
	SELECT 
	id,
	title,
	body
	FROM notes
	ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	notes := []domain.Note{}
	for rows.Next() {
		note := domain.Note{}
		if err := rows.Scan(&note.Id, &note.Title, &note.Body); err != nil {
			return nil, err
		}
		notes = append(notes, note)
	}

	return notes, nil
}

func (s *Store) Create(note domain.Note) error {
	// if note.Id == 0 {
	// 	note.Id = int(time.Now().UTC().UnixNano())
	// }

	// upsertQuery := `INSERT INTO notes (id, title, body, created_at)
	// VALUES(?, ?, ?, ?)
	// ON CONFLICT(id) DO UPDATE SET
	// 	title = excluded.title,
	// 	body = excluded.body,
	// 	created_at = excluded.created_at;`

	// if _, err := s.db.Exec(upsertQuery,note.Id, note.Title, note.Body, note.CreateAt,); err != nil {
	// 	return err
	// }

	s.db.Exec(
		`
		INSERT INTO notes (
		id,
		title,
		body,
		created_at
		)
	    VALUES(?, ?, ?, ?)
		`,
		note.Id,
		note.Title,
		note.Body,
		note.CreateAt,
	)

	return nil
}

func (s *Store) Delete(id int) error {
	if id == 0 {
		return fmt.Errorf("invalid id: %d", id)
	}

	_, err := s.db.Exec("DELETE FROM notes WHERE id = ?", id)
	if err != nil {
		return err
	}

	return nil
}

func (s *Store) Update(id int, newBody string) error {
	if id == 0 {
		return fmt.Errorf("invalid id: %d", id)
	}
	if newBody == "" {
		return fmt.Errorf("body cannot be empty")
	}

	res, err := s.db.Exec("UPDATE notes SET body = ? WHERE id = ?", newBody, id)
	if err != nil {
		return err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}
