package domain

import (
	"errors"
	"strings"
)

var (
	ErrBookNotFound  = errors.New("book not found")
	ErrInvalidTitle  = errors.New("title must be between 1 and 255 characters")
	ErrInvalidAuthor = errors.New("author must be between 1 and 100 characters")
	ErrInvalidCount  = errors.New("count must be greater than 0")
)

const (
	titleMaxLen  = 255
	authorMaxLen = 100
)

type Book struct {
	Id     uint16
	Count  uint
	Title  string
	Author string
}

func (b Book) Validate() error {
	title := strings.TrimSpace(b.Title)
	if len(title) == 0 || len(title) > titleMaxLen {
		return ErrInvalidTitle
	}
	author := strings.TrimSpace(b.Author)
	if len(author) == 0 || len(author) > authorMaxLen {
		return ErrInvalidAuthor
	}
	if b.Count == 0 {
		return ErrInvalidCount
	}
	return nil
}
