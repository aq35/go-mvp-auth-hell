package main

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/aq35/go-mvp-auth-hell/domain"
	"github.com/aq35/go-mvp-auth-hell/mvp_hardcode"
	"github.com/aq35/go-mvp-auth-hell/policy_abac"
)

type operation struct {
	action domain.Action
	run    func(domain.User, domain.Document) (string, error)
}

func main() {
	users := []domain.User{
		{ID: "u1", Name: "Admin Free", Role: "Admin", Department: "HR", Plan: "Free"},
		{ID: "u1", Name: "Admin Pro", Role: "Admin", Department: "HR", Plan: "Pro"},
		{ID: "u2", Name: "Member owner", Role: "Member", Department: "Engineering", Plan: "Free"},
		{ID: "u3", Name: "Member other", Role: "Member", Department: "HR", Plan: "Pro"},
		{ID: "u4", Name: "Manager same", Role: "Manager", Department: "Engineering", Plan: "Free"},
		{ID: "u2", Name: "Manager other/owner", Role: "Manager", Department: "HR", Plan: "Pro"},
	}
	documents := []domain.Document{
		{ID: "doc1", Title: "社内ガイド", AuthorID: "u2", Department: "Engineering"},
		{ID: "doc2", Title: "機密計画", AuthorID: "u2", Department: "Engineering", IsConfidential: true},
	}
	auth := policy_abac.NewDefaultAuthorizer(policy_abac.Environment{Now: time.Now()})
	service := policy_abac.NewService(auth)

	for _, implementation := range []struct {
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
	} {
		fmt.Printf("\n[%s]\n", implementation.name)
		for _, doc := range documents {
			fmt.Printf("\n%s (department=%s, confidential=%t)\n", doc.Title, doc.Department, doc.IsConfidential)
			for _, user := range users {
				// []Action contains strings only and is always JSON-serializable.
				actions, err := json.Marshal(implementation.allowedActions(user, doc))
				if err != nil {
					panic(err)
				}
				fmt.Printf("%s (%s): %s\n", user.Name, user.Plan, actions)
				for _, operation := range implementation.operations {
					message, err := operation.run(user, doc)
					if err != nil {
						fmt.Printf("  %-9s => DENY (%v)\n", operation.action, err)
						continue
					}
					fmt.Printf("  %-9s => ALLOW (%s)\n", operation.action, message)
				}
			}
		}
	}
}
