package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/aq35/go-mvp-auth-hell/domain"
	"github.com/aq35/go-mvp-auth-hell/mvp_hardcode"
	"github.com/aq35/go-mvp-auth-hell/policy_abac"
)

// Golden tables express the specification independently of either implementation.
// Each result checks both the operation and the frontend's exact ordered list.
func TestAuthorizationMatrix(t *testing.T) {
	auth := policy_abac.NewDefaultAuthorizer(policy_abac.Environment{})
	service := policy_abac.NewService(auth)
	implementations := []struct {
		name           string
		allowedActions func(domain.User, domain.Document) []domain.Action
		operations     []operation
	}{
		{"mvp_hardcode", mvp_hardcode.AllowedActions, []operation{
			{domain.ActionView, mvp_hardcode.ViewDocument},
			{domain.ActionEdit, mvp_hardcode.EditDocument},
			{domain.ActionDelete, mvp_hardcode.DeleteDocument},
			{domain.ActionExportPDF, mvp_hardcode.ExportPDF},
		}},
		{"policy_abac", service.AllowedActions, []operation{
			{domain.ActionView, service.ViewDocument},
			{domain.ActionEdit, service.EditDocument},
			{domain.ActionDelete, service.DeleteDocument},
			{domain.ActionExportPDF, service.ExportPDF},
		}},
	}
	// Columns: other department/other author, other department/owner,
	// same department/other author, same department/owner.
	roleCases := []struct {
		role         string
		normal       [4][3]bool // View, Edit, Delete for each relationship
		confidential [4][3]bool
	}{
		{"Admin",
			[4][3]bool{{true, true, true}, {true, true, true}, {true, true, true}, {true, true, true}},
			[4][3]bool{{true, true, true}, {true, true, true}, {true, true, true}, {true, true, true}}},
		{"Manager",
			[4][3]bool{{false, false, false}, {false, false, false}, {true, true, true}, {true, true, true}},
			[4][3]bool{{false, false, false}, {false, false, false}, {true, true, true}, {true, true, true}}},
		{"Member",
			[4][3]bool{{true, false, false}, {true, true, true}, {true, false, false}, {true, true, true}},
			[4][3]bool{{true, false, false}, {true, true, false}, {true, false, false}, {true, true, false}}},
		{"Guest", [4][3]bool{}, [4][3]bool{}},
		{"", [4][3]bool{}, [4][3]bool{}},
		{"admin", [4][3]bool{}, [4][3]bool{}},
	}
	plans := []struct {
		name   string
		export bool
	}{{"Free", false}, {"Pro", true}, {"", false}, {"Enterprise", false}, {"pro", false}}
	for _, implementation := range implementations {
		for _, role := range roleCases {
			for _, plan := range plans {
				for deptIndex, department := range []string{"HR", "Engineering"} {
					for ownerIndex, author := range []string{"other", "user1"} {
						for _, confidential := range []bool{false, true} {
							name := fmt.Sprintf("%s/role=%s/plan=%s/dept=%s/author=%s/confidential=%t", implementation.name, role.role, plan.name, department, author, confidential)
							t.Run(name, func(t *testing.T) {
								user := domain.User{ID: "user1", Name: "Tester", Role: role.role, Department: "Engineering", Plan: plan.name}
								doc := domain.Document{ID: "doc1", Title: "Guide", AuthorID: author, Department: department, IsConfidential: confidential}
								expected := role.normal[deptIndex*2+ownerIndex]
								if confidential {
									expected = role.confidential[deptIndex*2+ownerIndex]
								}
								allowed := [4]bool{expected[0], expected[1], expected[2], plan.export}
								wantActions := make([]domain.Action, 0)
								for i, op := range implementation.operations {
									if allowed[i] {
										wantActions = append(wantActions, op.action)
									}
									checkOperation(t, op, user, doc, allowed[i])
									if got := auth.Can(user, op.action, doc); got != allowed[i] {
										t.Errorf("Can(%s) = %v, want %v", op.action, got, allowed[i])
									}
								}
								checkActions(t, implementation.allowedActions(user, doc), wantActions)
								checkActions(t, auth.AllowedActions(user, doc), wantActions)
							})
						}
					}
				}
			}
		}
	}
}

func checkOperation(t *testing.T, op operation, user domain.User, doc domain.Document, allowed bool) {
	t.Helper()
	message, err := op.run(user, doc)
	if allowed {
		want := fmt.Sprintf("%s: %s (%s)", op.action, doc.Title, doc.ID)
		if err != nil || message != want {
			t.Errorf("%s: got (%q, %v), want (%q, nil)", op.action, message, err, want)
		}
	} else if !errors.Is(err, domain.ErrForbidden) || message != "" {
		t.Errorf("%s: got (%q, %v), want empty result and ErrForbidden", op.action, message, err)
	}
}

func checkActions(t *testing.T, got, want []domain.Action) {
	t.Helper()
	if got == nil || !slices.Equal(got, want) {
		t.Errorf("AllowedActions = %#v, want %#v", got, want)
	}
	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if len(want) == 0 && string(encoded) != "[]" {
		t.Errorf("empty permissions JSON = %s, want []", encoded)
	}
}

func TestMissingAttributesDoNotGrantOwnershipOrDepartmentAccess(t *testing.T) {
	service := policy_abac.NewService(policy_abac.NewDefaultAuthorizer(policy_abac.Environment{}))
	for _, tc := range []struct {
		name string
		user domain.User
		doc  domain.Document
		want []domain.Action
	}{
		{"empty owner IDs", domain.User{Role: "Member", Plan: "Free"}, domain.Document{}, []domain.Action{domain.ActionView}},
		{"missing author", domain.User{ID: "u1", Role: "Member"}, domain.Document{}, []domain.Action{domain.ActionView}},
		{"empty departments", domain.User{ID: "u1", Role: "Manager", Plan: "Free"}, domain.Document{AuthorID: "u1"}, []domain.Action{}},
		{"missing doc department", domain.User{Role: "Manager", Department: "Engineering"}, domain.Document{}, []domain.Action{}},
		{"missing user department", domain.User{Role: "Manager"}, domain.Document{Department: "Engineering"}, []domain.Action{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkActions(t, mvp_hardcode.AllowedActions(tc.user, tc.doc), tc.want)
			checkActions(t, service.AllowedActions(tc.user, tc.doc), tc.want)
			for _, op := range []operation{
				{domain.ActionView, mvp_hardcode.ViewDocument}, {domain.ActionView, service.ViewDocument},
				{domain.ActionEdit, mvp_hardcode.EditDocument}, {domain.ActionEdit, service.EditDocument},
				{domain.ActionDelete, mvp_hardcode.DeleteDocument}, {domain.ActionDelete, service.DeleteDocument},
				{domain.ActionExportPDF, mvp_hardcode.ExportPDF}, {domain.ActionExportPDF, service.ExportPDF},
			} {
				checkOperation(t, op, tc.user, tc.doc, slices.Contains(tc.want, op.action))
			}
		})
	}
}

// A frontend permission snapshot is not authority to execute a later request.
func TestOperationsRecheckChangedAttributes(t *testing.T) {
	service := policy_abac.NewService(policy_abac.NewDefaultAuthorizer(policy_abac.Environment{}))
	for _, implementation := range []struct {
		name   string
		list   func(domain.User, domain.Document) []domain.Action
		delete func(domain.User, domain.Document) (string, error)
		export func(domain.User, domain.Document) (string, error)
	}{
		{"hardcode", mvp_hardcode.AllowedActions, mvp_hardcode.DeleteDocument, mvp_hardcode.ExportPDF},
		{"policy", service.AllowedActions, service.DeleteDocument, service.ExportPDF},
	} {
		t.Run(implementation.name, func(t *testing.T) {
			user := domain.User{ID: "u1", Role: "Member", Plan: "Pro"}
			doc := domain.Document{AuthorID: "u1"}
			checkActions(t, implementation.list(user, doc), []domain.Action{domain.ActionView, domain.ActionEdit, domain.ActionDelete, domain.ActionExportPDF})
			doc.IsConfidential = true
			user.Plan = "Free"
			checkOperation(t, operation{domain.ActionDelete, implementation.delete}, user, doc, false)
			checkOperation(t, operation{domain.ActionExportPDF, implementation.export}, user, doc, false)
			checkActions(t, implementation.list(user, doc), []domain.Action{domain.ActionView, domain.ActionEdit})
		})
	}
}
