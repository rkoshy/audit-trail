/* This Source Code Form is subject to the terms of the Mozilla Public
 * License, v. 2.0. If a copy of the MPL was not distributed with this
 * file, You can obtain one at http://mozilla.org/MPL/2.0/. */

package audit_test

import (
	"context"
	"testing"

	audit "github.com/rkoshy/audit-trail"
)

func BenchmarkDiff_SimpleStruct(b *testing.B) {
	before := Queue{
		ID:          123,
		Name:        "Sales",
		Description: "Sales queue",
		Enabled:     true,
	}

	after := Queue{
		ID:          123,
		Name:        "Support",
		Description: "Support queue",
		Enabled:     false,
	}

	auditor := audit.New()
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = auditor.Diff(ctx, before, after)
	}
}

func BenchmarkDiff_WithSlice(b *testing.B) {
	before := Queue{
		ID:   123,
		Name: "Sales",
		Tags: []Tag{
			{ID: 1, Key: "region", Value: "us-west"},
			{ID: 2, Key: "priority", Value: "high"},
			{ID: 3, Key: "tier", Value: "standard"},
		},
	}

	after := Queue{
		ID:   123,
		Name: "Sales",
		Tags: []Tag{
			{ID: 1, Key: "region", Value: "us-east"},
			{ID: 2, Key: "priority", Value: "high"},
			{ID: 4, Key: "tier", Value: "premium"},
		},
	}

	auditor := audit.New()
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = auditor.Diff(ctx, before, after)
	}
}

func BenchmarkDiff_WithResolver(b *testing.B) {
	resolver := audit.NewMapResolver(map[any]string{
		100: "alice@example.com",
		200: "bob@example.com",
	})

	before := Queue{
		ID:      123,
		Name:    "Sales",
		OwnerID: 100,
	}

	after := Queue{
		ID:      123,
		Name:    "Sales",
		OwnerID: 200,
	}

	auditor := audit.New(audit.WithResolver("user", resolver))
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = auditor.Diff(ctx, before, after)
	}
}
