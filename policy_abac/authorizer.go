// Package policy_abac separates authorization policies from business operations.
package policy_abac

import (
	"slices"
	"time"

	"github.com/aq35/go-mvp-auth-hell/domain"
)

// Environment is a snapshot supplied by trusted application code per request.
// The current requirements have no time restrictions, so Now is not used yet.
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
	if !slices.Contains(domain.Actions(), action) {
		return false
	}
	for _, policy := range auth.policies {
		if policy != nil && policy(user, action, doc, auth.environment) {
			return true
		}
	}
	return false
}

// AllowedActions uses exactly the same decision path as business operations.
// No business operation is executed. Empty permissions encode as [] rather than null.
func (auth Authorizer) AllowedActions(user domain.User, doc domain.Document) []domain.Action {
	actions := make([]domain.Action, 0)
	for _, action := range domain.Actions() {
		if auth.Can(user, action, doc) {
			actions = append(actions, action)
		}
	}
	return actions
}
