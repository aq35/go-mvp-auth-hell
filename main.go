package main

import (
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
		{ID: "u1", Name: "Alice", Role: "Admin"},
		{ID: "u2", Name: "Bob", Role: "Member"},
	}
	doc := domain.Document{ID: "doc1", Title: "社内ガイド", AuthorID: "u2"}
	auth := policy_abac.NewAuthorizer(
		policy_abac.Environment{Now: time.Now()},
		policy_abac.AdminPolicy,
		policy_abac.MemberViewPolicy,
	)
	service := policy_abac.NewService(auth)

	for _, implementation := range []struct {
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
	} {
		fmt.Printf("\n[%s]\n", implementation.name)
		for _, user := range users {
			for _, operation := range implementation.operations {
				message, err := operation.run(user, doc)
				if err != nil {
					fmt.Printf("%-6s %-6s => DENY (%v)\n", user.Role, operation.action, err)
					continue
				}
				fmt.Printf("%-6s %-6s => ALLOW (%s)\n", user.Role, operation.action, message)
			}
		}
	}
}
