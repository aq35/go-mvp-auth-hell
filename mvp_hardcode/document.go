// Package mvp_hardcode deliberately repeats role checks in business functions.
package mvp_hardcode

import (
	"fmt"

	"github.com/aq35/go-mvp-auth-hell/domain"
)

// The business operations return demo messages; they do not persist documents.
func ViewDocument(user domain.User, doc domain.Document) (string, error) {
	if !(user.Role == "Admin" || user.Role == "Member" ||
		(user.Role == "Manager" && user.Department != "" && user.Department == doc.Department)) {
		return "", domain.ErrForbidden
	}
	return fmt.Sprintf("View: %s (%s)", doc.Title, doc.ID), nil
}

func EditDocument(user domain.User, doc domain.Document) (string, error) {
	if !(user.Role == "Admin" ||
		(user.Role == "Manager" && user.Department != "" && user.Department == doc.Department) ||
		(user.Role == "Member" && user.ID != "" && user.ID == doc.AuthorID)) {
		return "", domain.ErrForbidden
	}
	return fmt.Sprintf("Edit: %s (%s)", doc.Title, doc.ID), nil
}

func DeleteDocument(user domain.User, doc domain.Document) (string, error) {
	if !(user.Role == "Admin" ||
		(user.Role == "Manager" && user.Department != "" && user.Department == doc.Department) ||
		(user.Role == "Member" && user.ID != "" && user.ID == doc.AuthorID && !doc.IsConfidential)) {
		return "", domain.ErrForbidden
	}
	return fmt.Sprintf("Delete: %s (%s)", doc.Title, doc.ID), nil
}

func ExportPDF(user domain.User, doc domain.Document) (string, error) {
	if user.Plan != "Pro" {
		return "", domain.ErrForbidden
	}
	return fmt.Sprintf("ExportPDF: %s (%s)", doc.Title, doc.ID), nil
}

// AllowedActions duplicates the guards because this design keeps authorization
// inside business functions. Never execute those functions to probe permissions:
// a real Edit/Delete/Export implementation would have side effects.
func AllowedActions(user domain.User, doc domain.Document) []domain.Action {
	actions := make([]domain.Action, 0)
	if user.Role == "Admin" || user.Role == "Member" ||
		(user.Role == "Manager" && user.Department != "" && user.Department == doc.Department) {
		actions = append(actions, domain.ActionView)
	}
	if user.Role == "Admin" ||
		(user.Role == "Manager" && user.Department != "" && user.Department == doc.Department) ||
		(user.Role == "Member" && user.ID != "" && user.ID == doc.AuthorID) {
		actions = append(actions, domain.ActionEdit)
	}
	if user.Role == "Admin" ||
		(user.Role == "Manager" && user.Department != "" && user.Department == doc.Department) ||
		(user.Role == "Member" && user.ID != "" && user.ID == doc.AuthorID && !doc.IsConfidential) {
		actions = append(actions, domain.ActionDelete)
	}
	if user.Plan == "Pro" {
		actions = append(actions, domain.ActionExportPDF)
	}
	return actions
}
