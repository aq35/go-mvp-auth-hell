// Package policy_abac separates authorization policies from business operations.
package policy_abac

import (
	"time"

	"github.com/aq35/go-mvp-auth-hell/domain"
)

// Environment is a snapshot supplied by trusted application code per request.
// The MVP has no time restrictions, so its policies do not use Now yet.
type Environment struct {
	Now time.Time
}

// Policy evaluates user, resource, action, and environment attributes.
// true grants access; false means this policy does not grant access, not a veto.
type Policy func(domain.User, domain.Action, domain.Document, Environment) bool

type Authorizer struct {
	environment Environment
	policies    []Policy
}

// NewAuthorizer uses permit-if-any semantics. No matching policy means denial.
// With no policies (including a zero-value Authorizer), all access is denied.
func NewAuthorizer(environment Environment, policies ...Policy) Authorizer {
	return Authorizer{
		environment: environment,
		policies:    append([]Policy(nil), policies...),
	}
}

func (auth Authorizer) Can(user domain.User, action domain.Action, doc domain.Document) bool {
	switch action {
	case domain.ActionView, domain.ActionEdit, domain.ActionDelete:
	default:
		return false
	}
	for _, policy := range auth.policies {
		if policy != nil && policy(user, action, doc, auth.environment) {
			return true
		}
	}
	return false
}

func AdminPolicy(user domain.User, _ domain.Action, _ domain.Document, _ Environment) bool {
	return user.Role == "Admin"
}

func MemberViewPolicy(user domain.User, action domain.Action, _ domain.Document, _ Environment) bool {
	return user.Role == "Member" && action == domain.ActionView
}
