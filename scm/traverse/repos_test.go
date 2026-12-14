// Copyright 2022 Drone.IO Inc. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package traverse

import (
	"context"
	"fmt"
	"testing"

	"github.com/drone/go-scm/scm"
)

type mockRepoService struct {
	scm.RepositoryService
	listFn func(ctx context.Context, opts scm.ListOptions) ([]*scm.Repository, *scm.Response, error)
}

func (m *mockRepoService) List(ctx context.Context, opts scm.ListOptions) ([]*scm.Repository, *scm.Response, error) {
	return m.listFn(ctx, opts)
}

func TestRepos(t *testing.T) {
	client := &scm.Client{
		Repositories: &mockRepoService{
			listFn: func(_ context.Context, opts scm.ListOptions) ([]*scm.Repository, *scm.Response, error) {
				if opts.Page <= 1 {
					return []*scm.Repository{{Name: "repo-1"}, nil}, &scm.Response{
						Page: scm.Page{Next: 2, Last: 2},
					}, nil
				}
				return []*scm.Repository{{Name: "repo-2"}}, &scm.Response{
					Page: scm.Page{Next: 0, Last: 2},
				}, nil
			},
		},
	}

	got, err := Repos(context.Background(), client, scm.AdditionalInfo{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2 repos, got %d", len(got))
	}
}

func TestReposV2_ParallelPagination(t *testing.T) {
	client := &scm.Client{
		Repositories: &mockRepoService{
			listFn: func(_ context.Context, opts scm.ListOptions) ([]*scm.Repository, *scm.Response, error) {
				page := opts.Page
				if page == 0 {
					page = 1
				}
				next := page + 1
				if page >= 4 {
					next = 0
				}
				return []*scm.Repository{{Name: fmt.Sprintf("repo-%d", page)}}, &scm.Response{
					Page: scm.Page{Next: next, Last: 4},
				}, nil
			},
		},
	}

	got, err := ReposV2(context.Background(), client, scm.ListOptions{Size: 1, MaxPage: 3})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("want 3 repos (capped by MaxPage=3), got %d", len(got))
	}
}

func TestReposV2_SinglePageShortCircuit(t *testing.T) {
	calls := 0
	client := &scm.Client{
		Repositories: &mockRepoService{
			listFn: func(_ context.Context, opts scm.ListOptions) ([]*scm.Repository, *scm.Response, error) {
				calls++
				return []*scm.Repository{{Name: fmt.Sprintf("repo-%d", opts.Page)}}, &scm.Response{
					Page: scm.Page{Next: opts.Page + 1, Last: 5},
				}, nil
			},
		},
	}

	got, err := ReposV2(context.Background(), client, scm.ListOptions{Page: 2, Size: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if calls != 1 || len(got) != 1 {
		t.Fatalf("want 1 call and 1 repo when Page>0 and MaxPage==0, got %d calls and %d repos", calls, len(got))
	}
}
