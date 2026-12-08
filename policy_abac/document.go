package policy_abac

import (
	"fmt"

	"github.com/aq35/go-mvp-auth-hell/domain"
)

type Service struct {
	auth Authorizer
}

func NewService(auth Authorizer) Service {
	return Service{auth: auth}
}

// The business operations return demo messages; they do not persist documents.
func (s Service) ViewDocument(user domain.User, doc domain.Document) (string, error) {
	if !s.auth.Can(user, domain.ActionView, doc) {
		return "", domain.ErrForbidden
	}
	return fmt.Sprintf("View: %s (%s)", doc.Title, doc.ID), nil
}

func (s Service) EditDocument(user domain.User, doc domain.Document) (string, error) {
	if !s.auth.Can(user, domain.ActionEdit, doc) {
		return "", domain.ErrForbidden
	}
	return fmt.Sprintf("Edit: %s (%s)", doc.Title, doc.ID), nil
}

func (s Service) DeleteDocument(user domain.User, doc domain.Document) (string, error) {
	if !s.auth.Can(user, domain.ActionDelete, doc) {
		return "", domain.ErrForbidden
	}
	return fmt.Sprintf("Delete: %s (%s)", doc.Title, doc.ID), nil
}

func (s Service) ExportPDF(user domain.User, doc domain.Document) (string, error) {
	if !s.auth.Can(user, domain.ActionExportPDF, doc) {
		return "", domain.ErrForbidden
	}
	return fmt.Sprintf("ExportPDF: %s (%s)", doc.Title, doc.ID), nil
}

func (s Service) AllowedActions(user domain.User, doc domain.Document) []domain.Action {
	return s.auth.AllowedActions(user, doc)
}
