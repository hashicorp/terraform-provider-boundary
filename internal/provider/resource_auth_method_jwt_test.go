// Copyright IBM Corp. 2020, 2026
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestResourceAuthMethodCheckSubClaimChanged(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		oldValues []string
		newValues []string
		want      bool
	}{
		{
			name:      "no subject mapping",
			oldValues: []string{"preferred_username=name"},
			newValues: []string{"email=name"},
		},
		{
			name:      "subject mapping moves without changing",
			oldValues: []string{"oid=sub", "preferred_username=name"},
			newValues: []string{"email=name", "oid=sub"},
		},
		{
			name:      "subject mapping changes",
			oldValues: []string{"oid=sub"},
			newValues: []string{"uid=sub"},
			want:      true,
		},
		{
			name:      "subject mapping added",
			newValues: []string{"oid=sub"},
			want:      true,
		},
		{
			name:      "subject mapping removed",
			oldValues: []string{"oid=sub"},
			want:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var changed bool
			require.NotPanics(t, func() {
				changed = resourceAuthMethodCheckSubClaimChanged(t.Context(), tt.oldValues, tt.newValues, nil)
			})
			require.Equal(t, tt.want, changed)
		})
	}
}
