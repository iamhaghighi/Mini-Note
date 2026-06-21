package domain

import "time"

type Note struct {
	Id       int
	Title    string
	Body     string
	CreateAt time.Time
}
