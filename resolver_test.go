/* This Source Code Form is subject to the terms of the Mozilla Public
 * License, v. 2.0. If a copy of the MPL was not distributed with this
 * file, You can obtain one at http://mozilla.org/MPL/2.0/. */

package audit_test

import (
	"context"
	"testing"

	audit "github.com/rkoshy/audit-trail"
)

func TestMapResolver(t *testing.T) {
	resolver := audit.NewMapResolver(map[any]string{
		100: "alice@example.com",
		200: "bob@example.com",
	})

	req := audit.RefRequest{
		EntityType: "user",
		IDs:        []any{100, 200, 999},
	}

	result, err := resolver.Resolve(context.Background(), req)
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}

	if result[100] != "alice@example.com" {
		t.Errorf("Expected alice@example.com, got %s", result[100])
	}
	if result[200] != "bob@example.com" {
		t.Errorf("Expected bob@example.com, got %s", result[200])
	}
	// Unresolved IDs should not appear in results
	if _, found := result[999]; found {
		t.Errorf("Expected 999 to not be in results, got %s", result[999])
	}
}

func TestChainResolver(t *testing.T) {
	resolver1 := audit.NewMapResolver(map[any]string{
		100: "alice@example.com",
	})

	resolver2 := audit.NewMapResolver(map[any]string{
		200: "bob@example.com",
	})

	chain := audit.NewChainResolver(resolver1, resolver2)

	req := audit.RefRequest{
		EntityType: "user",
		IDs:        []any{100, 200},
	}

	result, err := chain.Resolve(context.Background(), req)
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}

	if result[100] != "alice@example.com" {
		t.Errorf("Expected alice@example.com, got %s", result[100])
	}
	if result[200] != "bob@example.com" {
		t.Errorf("Expected bob@example.com, got %s", result[200])
	}
}

func TestResolverFunc(t *testing.T) {
	resolverFunc := audit.ResolverFunc(func(ctx context.Context, req audit.RefRequest) (map[any]string, error) {
		result := make(map[any]string)
		for _, id := range req.IDs {
			result[id] = "resolved"
		}
		return result, nil
	})

	req := audit.RefRequest{
		EntityType: "test",
		IDs:        []any{1, 2, 3},
	}

	result, err := resolverFunc.Resolve(context.Background(), req)
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}

	if len(result) != 3 {
		t.Errorf("Expected 3 results, got %d", len(result))
	}

	for _, id := range req.IDs {
		if result[id] != "resolved" {
			t.Errorf("Expected 'resolved' for ID %v, got %s", id, result[id])
		}
	}
}
