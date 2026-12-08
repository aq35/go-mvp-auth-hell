// Package domain contains the data shared by both authorization examples.
package domain

import "errors"

type User struct {
	ID         string
	Name       string
	Role       string
	Department string
	Plan       string // Organization plan resolved by trusted application code.
}

type Document struct {
	ID             string
	Title          string
	AuthorID       string
	Department     string
	IsConfidential bool
}

type Action string

const (
	ActionView      Action = "View"
	ActionEdit      Action = "Edit"
	ActionDelete    Action = "Delete"
	ActionExportPDF Action = "ExportPDF"
)

// Actions returns a fresh slice in the stable order used by the frontend.
func Actions() []Action {
	return []Action{ActionView, ActionEdit, ActionDelete, ActionExportPDF}
}

var ErrForbidden = errors.New("forbidden")
