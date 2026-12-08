// Package mvp_hardcode deliberately repeats role checks in business functions.
package mvp_hardcode

import (
	"fmt"

	"github.com/aq35/go-mvp-auth-hell/domain"
)

// The business operations return demo messages; they do not persist documents.
func ViewDocument(user domain.User, doc domain.Document) (string, error) {
	if user.Role != "Admin" && user.Role != "Member" {
		return "", domain.ErrForbidden
	}
	return fmt.Sprintf("View: %s (%s)", doc.Title, doc.ID), nil
}

func EditDocument(user domain.User, doc domain.Document) (string, error) {
	if user.Role != "Admin" {
		return "", domain.ErrForbidden
	}
	return fmt.Sprintf("Edit: %s (%s)", doc.Title, doc.ID), nil
}

func DeleteDocument(user domain.User, doc domain.Document) (string, error) {
	if user.Role != "Admin" {
		return "", domain.ErrForbidden
	}
	return fmt.Sprintf("Delete: %s (%s)", doc.Title, doc.ID), nil
}
