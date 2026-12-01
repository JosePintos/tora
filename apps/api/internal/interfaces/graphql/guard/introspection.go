// Package guard holds gqlgen handler extensions that reject operations before
// they execute.
package guard

import (
	"context"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/errcode"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

// NoIntrospection rejects operations that query __schema or __type.
//
// gqlgen already disables introspection unless extension.Introspection is
// installed, but it only fails when the field resolves, with an unclassified
// error the error presenter would log and report as INTERNAL_SERVER_ERROR.
// This extension rejects the operation up front as a validation failure
// instead, the way other GraphQL servers do. __typename stays allowed: clients
// use it to tell types apart, and it reveals nothing about the schema.
type NoIntrospection struct{}

var _ interface {
	graphql.HandlerExtension
	graphql.OperationContextMutator
} = NoIntrospection{}

// ExtensionName implements graphql.HandlerExtension.
func (NoIntrospection) ExtensionName() string { return "NoIntrospection" }

// Validate implements graphql.HandlerExtension.
func (NoIntrospection) Validate(graphql.ExecutableSchema) error { return nil }

// MutateOperationContext implements graphql.OperationContextMutator.
func (NoIntrospection) MutateOperationContext(_ context.Context, opCtx *graphql.OperationContext) *gqlerror.Error {
	if opCtx.Operation == nil || !introspects(opCtx.Operation.SelectionSet) {
		return nil
	}
	err := gqlerror.Errorf("introspection is disabled")
	errcode.Set(err, errcode.ValidationFailed)
	return err
}

// introspects reports whether a root selection set asks for __schema or
// __type. Those fields exist only on the query root, but they can be reached
// through fragments, so fragments are followed too. Validation has already
// rejected fragment cycles, so the recursion ends.
func introspects(selections ast.SelectionSet) bool {
	for _, selection := range selections {
		switch s := selection.(type) {
		case *ast.Field:
			if s.Name == "__schema" || s.Name == "__type" {
				return true
			}
		case *ast.InlineFragment:
			if introspects(s.SelectionSet) {
				return true
			}
		case *ast.FragmentSpread:
			if s.Definition != nil && introspects(s.Definition.SelectionSet) {
				return true
			}
		}
	}
	return false
}
