package service

import (
	"note_cli/internal/domain"
	"note_cli/internal/repository"
	"time"
)

type NoteService struct {
	repo repository.NoteRepository
}

func New(repo repository.NoteRepository) *NoteService {
	return &NoteService{
		repo: repo,
	}
}

func (n *NoteService) GetAll() ([]domain.Note, error) {
	return n.repo.GetAll()
}

func (n *NoteService) Create(note domain.Note) error {
	now := time.Now()
	return n.repo.Create(
		domain.Note{
			Id:       int(time.Now().UTC().UnixNano()),
			Title:    note.Title,
			Body:     note.Body,
			CreateAt: now,
		},
	)
}

func (n *NoteService) Delete(id int) error {
	if err := n.repo.Delete(id); err != nil {
		return err
	}
	return nil
}

func (n *NoteService) Update(id int, newBody string) error {
	if err := n.repo.Update(id, newBody); err != nil {
		return err
	}
	return nil
}
