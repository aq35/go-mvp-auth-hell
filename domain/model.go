// Package domain contains the data shared by both authorization examples.
package domain

import "errors"

type User struct {
	ID   string
	Name string
	Role string
}

type Document struct {
	ID       string
	Title    string
	AuthorID string
}

type Action string

const (
	ActionView   Action = "View"
	ActionEdit   Action = "Edit"
	ActionDelete Action = "Delete"
)

var ErrForbidden = errors.New("forbidden")
