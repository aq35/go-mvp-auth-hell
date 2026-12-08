package main

import (
	"errors"
	"fmt"
	"testing"

	"github.com/aq35/go-mvp-auth-hell/domain"
	"github.com/aq35/go-mvp-auth-hell/mvp_hardcode"
	"github.com/aq35/go-mvp-auth-hell/policy_abac"
)

func TestAuthorizationMatrix(t *testing.T) {
	service := policy_abac.NewService(policy_abac.NewAuthorizer(
		policy_abac.Environment{}, policy_abac.AdminPolicy, policy_abac.MemberViewPolicy,
	))
	implementations := []struct {
		name       string
		operations []operation
	}{
		{"mvp_hardcode", []operation{
			{domain.ActionView, mvp_hardcode.ViewDocument},
			{domain.ActionEdit, mvp_hardcode.EditDocument},
			{domain.ActionDelete, mvp_hardcode.DeleteDocument},
		}},
		{"policy_abac", []operation{
			{domain.ActionView, service.ViewDocument},
			{domain.ActionEdit, service.EditDocument},
			{domain.ActionDelete, service.DeleteDocument},
		}},
	}
	cases := []struct {
		role    string
		allowed [3]bool // View, Edit, Delete
	}{
		{"Admin", [3]bool{true, true, true}},
		{"Member", [3]bool{true, false, false}},
		{"Guest", [3]bool{false, false, false}},
		{"", [3]bool{false, false, false}},
		{"admin", [3]bool{false, false, false}},
	}
	for _, implementation := range implementations {
		for _, tc := range cases {
			for _, authorID := range []string{"user1", "another-user"} {
				for i, op := range implementation.operations {
					t.Run(fmt.Sprintf("%s/%s/author=%s/%s", implementation.name, tc.role, authorID, op.action), func(t *testing.T) {
						user := domain.User{ID: "user1", Name: "Tester", Role: tc.role}
						doc := domain.Document{ID: "doc1", Title: "Guide", AuthorID: authorID}
						message, err := op.run(user, doc)
						if tc.allowed[i] {
							want := fmt.Sprintf("%s: Guide (doc1)", op.action)
							if err != nil || message != want {
								t.Fatalf("got (%q, %v), want (%q, nil)", message, err, want)
							}
						} else if !errors.Is(err, domain.ErrForbidden) || message != "" {
							t.Fatalf("got (%q, %v), want empty result and ErrForbidden", message, err)
						}
					})
				}
			}
		}
	}
}
