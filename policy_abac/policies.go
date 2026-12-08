package policy_abac

import "github.com/aq35/go-mvp-auth-hell/domain"

// NewDefaultAuthorizer installs the complete application policy set.
// NewAuthorizer remains available for explicit, custom policy configurations.
func NewDefaultAuthorizer(environment Environment) Authorizer {
	return NewAuthorizer(environment,
		AdminPolicy,
		ManagerDepartmentPolicy,
		MemberViewPolicy,
		MemberOwnerEditPolicy,
		MemberOwnerDeletePolicy,
		ProExportPolicy,
	)
}

// Admin can view/edit/delete any document. Export is governed solely by Plan.
func AdminPolicy(user domain.User, action domain.Action, _ domain.Document, _ Environment) bool {
	return user.Role == "Admin" && isDocumentAction(action)
}

// Manager can view/edit/delete only documents in their own known department.
func ManagerDepartmentPolicy(user domain.User, action domain.Action, doc domain.Document, _ Environment) bool {
	return user.Role == "Manager" && user.Department != "" &&
		user.Department == doc.Department && isDocumentAction(action)
}

// Member can view any document; confidentiality restricts deletion only.
func MemberViewPolicy(user domain.User, action domain.Action, _ domain.Document, _ Environment) bool {
	return user.Role == "Member" && action == domain.ActionView
}

// Member can edit their own documents, including confidential ones.
func MemberOwnerEditPolicy(user domain.User, action domain.Action, doc domain.Document, _ Environment) bool {
	return user.Role == "Member" && action == domain.ActionEdit &&
		user.ID != "" && user.ID == doc.AuthorID
}

// Member can delete their own documents only when they are not confidential.
func MemberOwnerDeletePolicy(user domain.User, action domain.Action, doc domain.Document, _ Environment) bool {
	return user.Role == "Member" && action == domain.ActionDelete &&
		user.ID != "" && user.ID == doc.AuthorID && !doc.IsConfidential
}

// ExportPDF requires only Pro, independently of role, department and ownership.
func ProExportPolicy(user domain.User, action domain.Action, _ domain.Document, _ Environment) bool {
	return action == domain.ActionExportPDF && user.Plan == "Pro"
}

func isDocumentAction(action domain.Action) bool {
	switch action {
	case domain.ActionView, domain.ActionEdit, domain.ActionDelete:
		return true
	default:
		return false
	}
}
