/* This Source Code Form is subject to the terms of the Mozilla Public
 * License, v. 2.0. If a copy of the MPL was not distributed with this
 * file, You can obtain one at http://mozilla.org/MPL/2.0/. */

package audit

import (
	"context"
)

// MapResolver resolves references using an in-memory map (for testing)
type MapResolver struct {
	data map[any]string
}

// NewMapResolver creates a resolver from a map
func NewMapResolver(data map[any]string) *MapResolver {
	return &MapResolver{data: data}
}

func (r *MapResolver) Resolve(ctx context.Context, req RefRequest) (map[any]string, error) {
	result := make(map[any]string)
	for _, id := range req.IDs {
		if displayValue, ok := r.data[id]; ok {
			result[id] = displayValue
		}
	}
	return result, nil
}

// ChainResolver tries multiple resolvers in order
type ChainResolver struct {
	resolvers []ReferenceResolver
}

// NewChainResolver creates a resolver that tries multiple resolvers
func NewChainResolver(resolvers ...ReferenceResolver) *ChainResolver {
	return &ChainResolver{resolvers: resolvers}
}

func (r *ChainResolver) Resolve(ctx context.Context, req RefRequest) (map[any]string, error) {
	result := make(map[any]string)
	remaining := append([]any(nil), req.IDs...)

	for _, resolver := range r.resolvers {
		if len(remaining) == 0 {
			break
		}

		partialReq := RefRequest{
			EntityType: req.EntityType,
			IDs:        remaining,
		}

		partialResult, err := resolver.Resolve(ctx, partialReq)
		if err != nil {
			continue
		}

		for id, displayValue := range partialResult {
			result[id] = displayValue
		}

		newRemaining := []any{}
		for _, id := range remaining {
			if _, resolved := result[id]; !resolved {
				newRemaining = append(newRemaining, id)
			}
		}
		remaining = newRemaining
	}

	return result, nil
}
