/* This Source Code Form is subject to the terms of the Mozilla Public
 * License, v. 2.0. If a copy of the MPL was not distributed with this
 * file, You can obtain one at http://mozilla.org/MPL/2.0/. */

package audit_test

import (
	"context"
	"fmt"

	audit "github.com/rkoshy/audit-trail"
)

func ExampleAuditor_Diff() {
	type User struct {
		ID    int    `audit:"id"`
		Name  string `audit:"name"`
		Email string `audit:"email"`
	}

	before := User{ID: 1, Name: "Alice", Email: "alice@old.com"}
	after := User{ID: 1, Name: "Alice", Email: "alice@new.com"}

	auditor := audit.New()
	diff, _ := auditor.Diff(context.Background(), before, after)

	fmt.Println(diff.Summary)
	// Output: 1 updated
}

func ExampleAuditor_DiffEntity() {
	type Queue struct {
		ID   int    `audit:"id,entityId"`
		Name string `audit:"name,entityName"`
	}

	before := Queue{ID: 123, Name: "Sales"}
	after := Queue{ID: 123, Name: "Support"}

	auditor := audit.New()
	diff, _ := auditor.DiffEntity(context.Background(), "queue", 123, "Sales", before, after)

	fmt.Println(diff.EntityType)
	fmt.Println(diff.EntityID)
	// Output:
	// queue
	// 123
}

func ExampleWithResolver() {
	type Queue struct {
		ID      int `audit:"id"`
		OwnerID int `audit:"ownerId,ref:user,display:email"`
	}

	userResolver := audit.NewMapResolver(map[any]string{
		100: "alice@example.com",
		200: "bob@example.com",
	})

	before := Queue{ID: 123, OwnerID: 100}
	after := Queue{ID: 123, OwnerID: 200}

	auditor := audit.New(audit.WithResolver("user", userResolver))
	diff, _ := auditor.Diff(context.Background(), before, after)

	fmt.Println(diff.Changes[0].Description)
	// Output: Owner Id changed from alice@example.com to bob@example.com
}
