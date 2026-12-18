// Copyright 2026 Drone.IO Inc. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package origin

import (
	"context"
	"testing"
	"time"

	"github.com/drone/go-scm/scm"
	"github.com/google/go-cmp/cmp"
	"github.com/h2non/gock"
)

func TestRepositoryFind(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket").
		Reply(200).
		SetHeaders(mockHeaders).
		File("testdata/repo.json")

	client := NewDefault()
	got, res, err := client.Repositories.Find(context.Background(), "acme/rocket")
	if err != nil {
		t.Fatal(err)
	}

	want := &scm.Repository{
		ID:         "repo_01k2ja2000e0080000000000q4",
		Namespace:  "acme",
		Name:       "rocket",
		Branch:     "main",
		Private:    true,
		Visibility: scm.VisibilityPrivate,
		Clone:      "https://origin.cursor.com/git/acme/rocket.git",
		Link:       "https://cursor.com/codebase/acme/rocket",
		Created:    time.Date(2026, 8, 1, 9, 30, 0, 0, time.UTC),
		Updated:    time.Date(2026, 8, 2, 14, 45, 0, 0, time.UTC),
	}

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Unexpected Results (-want +got):\n%s", diff)
	}
	if res.ID != "req_01JABCDEF" {
		t.Errorf("Want X-Request-ID %q, got %q", "req_01JABCDEF", res.ID)
	}
}

func TestRepositoryList(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/installation/repos").
		MatchParam("pageSize", "10").
		Reply(200).
		SetHeaders(mockHeaders).
		File("testdata/repos.json")

	client := NewDefault()
	got, res, err := client.Repositories.List(context.Background(), scm.ListOptions{Size: 10})
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 {
		t.Fatalf("Want 1 repository, got %d", len(got))
	}
	if got[0].Visibility != scm.VisibilityInternal || !got[0].Private {
		t.Errorf("Want internal+private repo, got visibility=%v private=%v", got[0].Visibility, got[0].Private)
	}
	if res.Page.NextURL != "cursor_page_2" {
		t.Errorf("Want NextURL %q, got %q", "cursor_page_2", res.Page.NextURL)
	}
}

func TestRepositoryListV2(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/installation/repos").
		MatchParam("filter", "acme/rocket").
		MatchParam("pageToken", "cursor_page_2").
		Reply(200).
		File("testdata/repos.json")

	client := NewDefault()
	got, _, err := client.Repositories.ListV2(context.Background(), scm.RepoListOptions{
		ListOptions: scm.ListOptions{URL: "cursor_page_2"},
		RepoSearchTerm: scm.RepoSearchTerm{
			User:     "acme",
			RepoName: "rocket",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Name != "rocket" {
		t.Errorf("Unexpected ListV2 result: %+v", got)
	}
}

func TestStatusCreate(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Post("/v1/origin/repos/acme/rocket/check-runs").
		Reply(200).
		SetHeaders(mockHeaders).
		File("testdata/check_run.json")

	client := NewDefault()
	got, _, err := client.Repositories.CreateStatus(context.Background(), "acme/rocket", "a1b2c3d4", &scm.StatusInput{
		State:  scm.StateSuccess,
		Label:  "ci/harness",
		Title:  "Harness CI",
		Desc:   "Build passed",
		Target: "https://ci.example.com/builds/42",
	})
	if err != nil {
		t.Fatal(err)
	}

	want := &scm.Status{
		State:  scm.StateSuccess,
		Label:  "ci/harness",
		Title:  "Harness CI",
		Desc:   "Build passed",
		Target: "https://ci.example.com/builds/42",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Unexpected Results (-want +got):\n%s", diff)
	}
}

func TestStatusCreate_MirroredForbidden(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Post("/v1/origin/repos/acme/mirror/check-runs").
		Reply(403).
		JSON(map[string]interface{}{
			"code":    7,
			"message": "writes are not allowed on mirrored repositories",
		})

	client := NewDefault()
	_, res, err := client.Repositories.CreateStatus(context.Background(), "acme/mirror", "a1b2c3d4", &scm.StatusInput{
		State: scm.StateRunning,
		Label: "ci/harness",
	})
	if err == nil {
		t.Fatal("Expected 403 error on mirrored repo, got nil")
	}
	if res.Status != 403 {
		t.Errorf("Want HTTP 403, got %d", res.Status)
	}
}

func TestStatusList(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/commits/a1b2c3d4/check-runs").
		Reply(200).
		File("testdata/check_runs.json")

	client := NewDefault()
	got, res, err := client.Repositories.ListStatus(context.Background(), "acme/rocket", "a1b2c3d4", scm.ListOptions{})
	if err != nil {
		t.Fatal(err)
	}

	want := []*scm.Status{
		{
			State:  scm.StateSuccess,
			Label:  "ci/harness",
			Title:  "Harness CI",
			Desc:   "Build passed",
			Target: "https://ci.example.com/builds/42",
		},
		{
			State:  scm.StateRunning,
			Label:  "ci/lint",
			Title:  "Lint",
			Target: "https://ci.example.com/builds/43",
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Unexpected Results (-want +got):\n%s", diff)
	}
	if res.Page.NextURL != "cr_page_2" {
		t.Errorf("Want NextURL %q, got %q", "cr_page_2", res.Page.NextURL)
	}
}
