package core

import (
	"errors"
	"time"
)

var (
	ErrNoteNotFound     = errors.New("note not found")
	ErrTitleRequired    = errors.New("title is required")
	ErrTitleTooLong     = errors.New("title is too long")
	ErrNoFieldsToUpdate = errors.New("no fields to update")
)

// Note is the response model of a stored note.
type Note struct {
	ID        int64      `json:"id" example:"1"`
	Title     string     `json:"title" example:"First note"`
	Content   string     `json:"content" example:"Learning Swagger"`
	CreatedAt time.Time  `json:"createdAt" example:"2026-12-13T16:30:00Z"`
	UpdatedAt *time.Time `json:"updatedAt,omitempty" example:"2026-12-13T16:31:00Z"`
}

// NoteCreate contains the client-supplied fields for creation.
type NoteCreate struct {
	// Title must contain 1 to 200 Unicode characters after trimming.
	Title   string `json:"title" validate:"required" example:"First note"`
	Content string `json:"content" example:"Learning Swagger"`
}

// NoteUpdate changes only supplied non-null fields.
// At least one non-null field is required. Empty content clears its value.
type NoteUpdate struct {
	Title   *string `json:"title,omitempty" example:"Updated note"`
	Content *string `json:"content,omitempty" example:"Updated content"`
}

type ErrorResponse struct {
	Error string `json:"error" example:"note_not_found"`
}
