package policy_abac

import (
	"errors"
	"testing"
	"time"

	"github.com/aq35/go-mvp-auth-hell/domain"
)

func TestDefaultDeny(t *testing.T) {
	admin := domain.User{Role: "Admin"}
	for _, auth := range []Authorizer{{}, NewAuthorizer(Environment{}), NewAuthorizer(Environment{}, nil)} {
		for _, action := range []domain.Action{domain.ActionView, domain.ActionEdit, domain.ActionDelete} {
			if auth.Can(admin, action, domain.Document{}) {
				t.Fatalf("unconfigured authorizer allowed %s", action)
			}
		}
	}
	auth := NewAuthorizer(Environment{}, AdminPolicy, MemberViewPolicy)
	for _, action := range []domain.Action{"", "Publish", "view"} {
		if auth.Can(admin, action, domain.Document{}) {
			t.Fatalf("allowed unknown action %q", action)
		}
	}
}

// This test-only policy proves attributes reach policies; it is not an MVP rule.
func TestPolicyAttributes(t *testing.T) {
	deadline := time.Date(2026, time.December, 8, 12, 0, 0, 0, time.UTC)
	policy := func(user domain.User, action domain.Action, doc domain.Document, env Environment) bool {
		return user.Role == "Member" && user.ID == doc.AuthorID &&
			action == domain.ActionEdit && env.Now.Before(deadline)
	}
	for _, tc := range []struct {
		name   string
		role   string
		author string
		action domain.Action
		now    time.Time
		want   bool
	}{
		{"owner before deadline", "Member", "u1", domain.ActionEdit, deadline.Add(-time.Second), true},
		{"other author", "Member", "u2", domain.ActionEdit, deadline.Add(-time.Second), false},
		{"at deadline", "Member", "u1", domain.ActionEdit, deadline, false},
		{"other action", "Member", "u1", domain.ActionDelete, deadline.Add(-time.Second), false},
		{"other role", "Guest", "u1", domain.ActionEdit, deadline.Add(-time.Second), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			auth := NewAuthorizer(Environment{Now: tc.now}, policy)
			if got := auth.Can(domain.User{ID: "u1", Role: tc.role}, tc.action, domain.Document{AuthorID: tc.author}); got != tc.want {
				t.Fatalf("Can = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestServiceUsesConfiguredPolicies(t *testing.T) {
	service := NewService(NewAuthorizer(Environment{}))
	for _, run := range []func(domain.User, domain.Document) (string, error){
		service.ViewDocument, service.EditDocument, service.DeleteDocument,
	} {
		message, err := run(domain.User{Role: "Admin"}, domain.Document{})
		if message != "" || !errors.Is(err, domain.ErrForbidden) {
			t.Fatalf("got (%q, %v), want empty result and ErrForbidden", message, err)
		}
	}
}
