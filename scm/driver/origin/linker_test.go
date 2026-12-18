// Copyright 2026 Drone.IO Inc. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package origin

import (
	"context"
	"testing"

	"github.com/drone/go-scm/scm"
)

func TestLinker_Resource(t *testing.T) {
	tests := []struct {
		ref  scm.Reference
		want string
	}{
		{
			ref:  scm.Reference{Sha: "a1b2c3d"},
			want: "https://cursor.com/codebase/acme/rocket/commit/a1b2c3d",
		},
		{
			ref:  scm.Reference{Path: "refs/heads/main"},
			want: "https://cursor.com/codebase/acme/rocket/tree/main",
		},
		{
			ref:  scm.Reference{Path: "refs/tags/v1.0.0", Sha: "a1b2c3d"},
			want: "https://cursor.com/codebase/acme/rocket/tree/v1.0.0",
		},
		{
			ref:  scm.Reference{Path: "refs/pull/17/head"},
			want: "https://cursor.com/codebase/acme/rocket/pull/17",
		},
	}

	client := NewDefault()
	for _, test := range tests {
		got, err := client.Linker.Resource(context.Background(), "acme/rocket", test.ref)
		if err != nil {
			t.Fatal(err)
		}
		if got != test.want {
			t.Errorf("Want link %q, got %q", test.want, got)
		}
	}
}

func TestLinker_Diff(t *testing.T) {
	tests := []struct {
		src  scm.Reference
		dst  scm.Reference
		want string
	}{
		{
			src:  scm.Reference{Path: "refs/heads/main"},
			dst:  scm.Reference{Path: "refs/pull/17/head"},
			want: "https://cursor.com/codebase/acme/rocket/pull/17/files",
		},
		{
			src:  scm.Reference{Sha: "111"},
			dst:  scm.Reference{Sha: "222"},
			want: "https://cursor.com/codebase/acme/rocket/compare/111...222",
		},
	}

	client := NewDefault()
	for _, test := range tests {
		got, err := client.Linker.Diff(context.Background(), "acme/rocket", test.src, test.dst)
		if err != nil {
			t.Fatal(err)
		}
		if got != test.want {
			t.Errorf("Want diff link %q, got %q", test.want, got)
		}
	}
}
