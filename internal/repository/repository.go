package repository

import "note_cli/internal/domain"

type NoteRepository interface {
	GetAll() ([]domain.Note, error)
	Create(domain.Note) error
	Update(id int, newBody string) error
	Delete(id int) error
}