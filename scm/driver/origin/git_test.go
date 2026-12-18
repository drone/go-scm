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

func TestGitListBranches(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/branches").
		MatchParam("pageSize", "2").
		MatchParam("pageToken", "cursor_page_1").
		Reply(200).
		SetHeaders(mockHeaders).
		File("testdata/branches.json")

	client := NewDefault()
	got, res, err := client.Git.ListBranches(context.Background(), "acme/rocket", scm.ListOptions{Size: 2, URL: "cursor_page_1"})
	if err != nil {
		t.Fatal(err)
	}

	want := []*scm.Reference{
		{Name: "feature/login", Path: "refs/heads/feature/login", Sha: "3b1f9c2d8a7e6f5049c8b7a6d5e4f3a2b1c0d9e8"},
		{Name: "main", Path: "refs/heads/main", Sha: "9a41f0c3d2b8e7f6a5c4d3e2f1b0a9c8d7e6f5a4"},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Unexpected Results (-want +got):\n%s", diff)
	}
	if res.Page.NextURL != "cursor_page_2" {
		t.Errorf("Want next page token %q, got %q", "cursor_page_2", res.Page.NextURL)
	}
}

func TestGitListBranchesV2_Search(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/branches").
		Reply(200).
		SetHeaders(mockHeaders).
		File("testdata/branches.json")

	client := NewDefault()
	got, _, err := client.Git.ListBranchesV2(context.Background(), "acme/rocket", scm.BranchListOptions{SearchTerm: "LOGIN"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Name != "feature/login" {
		t.Errorf("Unexpected search result: %+v", got)
	}
}

func TestGitListBranchesV2_NoSearch(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/branches").
		Reply(200).
		SetHeaders(mockHeaders).
		File("testdata/branches.json")

	client := NewDefault()
	got, _, err := client.Git.ListBranchesV2(context.Background(), "acme/rocket", scm.BranchListOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Errorf("Want 2 branches, got %d", len(got))
	}
}

func TestGitFindBranch(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/git/ref/heads/feature/login").
		Reply(200).
		SetHeaders(mockHeaders).
		File("testdata/branch_ref.json")

	client := NewDefault()
	got, _, err := client.Git.FindBranch(context.Background(), "acme/rocket", "feature/login")
	if err != nil {
		t.Fatal(err)
	}

	want := &scm.Reference{
		Name: "feature/login",
		Path: "refs/heads/feature/login",
		Sha:  "3b1f9c2d8a7e6f5049c8b7a6d5e4f3a2b1c0d9e8",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Unexpected Results (-want +got):\n%s", diff)
	}
}

func TestGitFindBranch_NotFound(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/git/ref/heads/missing").
		Reply(404).
		JSON(map[string]interface{}{"code": 5, "message": "ref not found"})

	client := NewDefault()
	got, res, err := client.Git.FindBranch(context.Background(), "acme/rocket", "missing")
	if err == nil {
		t.Fatal("Expected error, got nil")
	}
	if got != nil {
		t.Errorf("Want nil reference on error, got %+v", got)
	}
	if res.Status != 404 {
		t.Errorf("Want HTTP 404, got %d", res.Status)
	}
}

func TestGitFindTag(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/git/ref/tags/v1.2.0").
		Reply(200).
		SetHeaders(mockHeaders).
		File("testdata/tag_ref.json")

	client := NewDefault()
	got, _, err := client.Git.FindTag(context.Background(), "acme/rocket", "v1.2.0")
	if err != nil {
		t.Fatal(err)
	}

	want := &scm.Reference{
		Name: "v1.2.0",
		Path: "refs/tags/v1.2.0",
		Sha:  "e1f0a9b8c7d6e5f4a3b2c1d0e9f8a7b6c5d4e3f2",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Unexpected Results (-want +got):\n%s", diff)
	}
}

func TestGitListTags_Wrapped(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/git/matching-refs").
		MatchParam("ref", "tags/").
		Reply(200).
		SetHeaders(mockHeaders).
		File("testdata/matching_refs.json")

	client := NewDefault()
	got, _, err := client.Git.ListTags(context.Background(), "acme/rocket", scm.ListOptions{})
	if err != nil {
		t.Fatal(err)
	}

	want := []*scm.Reference{
		{Name: "v1.0.0", Path: "refs/tags/v1.0.0", Sha: "9a41f0c3d2b8e7f6a5c4d3e2f1b0a9c8d7e6f5a4"},
		{Name: "v1.2.0", Path: "refs/tags/v1.2.0", Sha: "e1f0a9b8c7d6e5f4a3b2c1d0e9f8a7b6c5d4e3f2"},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Unexpected Results (-want +got):\n%s", diff)
	}
}

func TestGitListTags_BareArray(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/git/matching-refs").
		MatchParam("ref", "tags/").
		Reply(200).
		SetHeaders(mockHeaders).
		File("testdata/matching_refs_array.json")

	client := NewDefault()
	got, _, err := client.Git.ListTags(context.Background(), "acme/rocket", scm.ListOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Name != "v1.0.0" {
		t.Errorf("Unexpected result: %+v", got)
	}
}

func TestGitCreateBranch(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Post("/v1/origin/repos/acme/rocket/git/refs").
		JSON(map[string]string{
			"ref": "refs/heads/feature/login",
			"sha": "9a41f0c3d2b8e7f6a5c4d3e2f1b0a9c8d7e6f5a4",
		}).
		Reply(200).
		SetHeaders(mockHeaders).
		File("testdata/branch_ref.json")

	client := NewDefault()
	res, err := client.Git.CreateBranch(context.Background(), "acme/rocket", &scm.ReferenceInput{
		Name: "feature/login",
		Sha:  "9a41f0c3d2b8e7f6a5c4d3e2f1b0a9c8d7e6f5a4",
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != 200 {
		t.Errorf("Want HTTP 200, got %d", res.Status)
	}
}

func TestGitCreateBranch_MirroredForbidden(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Post("/v1/origin/repos/acme/mirror/git/refs").
		Reply(403).
		JSON(map[string]interface{}{
			"code":    7,
			"message": "writes are not allowed on mirrored repositories",
		})

	client := NewDefault()
	res, err := client.Git.CreateBranch(context.Background(), "acme/mirror", &scm.ReferenceInput{
		Name: "feature/login",
		Sha:  "9a41f0c3d2b8e7f6a5c4d3e2f1b0a9c8d7e6f5a4",
	})
	if err == nil {
		t.Fatal("Expected 403 error on mirrored repo, got nil")
	}
	if res.Status != 403 {
		t.Errorf("Want HTTP 403, got %d", res.Status)
	}
}

func TestEscapePath(t *testing.T) {
	if got, want := escapePath("feature/my branch"), "feature/my%20branch"; got != want {
		t.Errorf("Want %q, got %q", want, got)
	}
}

func TestGitFindCommit(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/commits/main").
		Reply(200).
		SetHeaders(mockHeaders).
		File("testdata/commit.json")

	client := NewDefault()
	got, _, err := client.Git.FindCommit(context.Background(), "acme/rocket", "main")
	if err != nil {
		t.Fatal(err)
	}

	want := &scm.Commit{
		Sha:     "9a41f0c3d2b8e7f6a5c4d3e2f1b0a9c8d7e6f5a4",
		Message: "Add launch telemetry",
		Link:    "https://cursor.com/codebase/acme/rocket/commit/9a41f0c3d2b8e7f6a5c4d3e2f1b0a9c8d7e6f5a4",
		Author: scm.Signature{
			Name:  "Jane Doe",
			Email: "jane@acme.dev",
			Date:  time.Date(2026, 8, 1, 9, 30, 0, 0, time.UTC),
		},
		Committer: scm.Signature{
			Name:  "John Roe",
			Email: "john@acme.dev",
			Date:  time.Date(2026, 8, 1, 9, 31, 0, 0, time.UTC),
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Unexpected Results (-want +got):\n%s", diff)
	}
}

func TestGitFindCommit_NotFound(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/commits/deadbeef").
		Reply(404).
		JSON(map[string]interface{}{"code": 5, "message": "commit not found"})

	client := NewDefault()
	got, res, err := client.Git.FindCommit(context.Background(), "acme/rocket", "deadbeef")
	if err == nil {
		t.Fatal("Expected error, got nil")
	}
	if got != nil {
		t.Errorf("Want nil commit on error, got %+v", got)
	}
	if res.Status != 404 {
		t.Errorf("Want HTTP 404, got %d", res.Status)
	}
}

func TestGitListCommits(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/commits").
		MatchParam("sha", "main").
		MatchParam("path", "src/telemetry.ts").
		MatchParam("pageSize", "2").
		Reply(200).
		SetHeaders(mockHeaders).
		File("testdata/commits.json")

	client := NewDefault()
	got, res, err := client.Git.ListCommits(context.Background(), "acme/rocket", scm.CommitListOptions{
		Ref:  "main",
		Path: "src/telemetry.ts",
		Size: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("Want 2 commits, got %d", len(got))
	}
	if got[0].Sha != "9a41f0c3d2b8e7f6a5c4d3e2f1b0a9c8d7e6f5a4" || got[1].Message != "Initial commit" {
		t.Errorf("Unexpected commits: %+v", got)
	}
	if res.Page.NextURL != "cursor_page_2" {
		t.Errorf("Want next page token %q, got %q", "cursor_page_2", res.Page.NextURL)
	}
}

func TestGitListChanges(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/commits/9a41f0c3/files").
		MatchParam("pageSize", "5").
		Reply(200).
		SetHeaders(mockHeaders).
		File("testdata/commit_files.json")

	client := NewDefault()
	got, res, err := client.Git.ListChanges(context.Background(), "acme/rocket", "9a41f0c3", scm.ListOptions{Size: 5})
	if err != nil {
		t.Fatal(err)
	}

	want := []*scm.Change{
		{Path: "src/telemetry.ts", Patch: "@@ -12,6 +12,9 @@\n import { ignite } from \"./ignition\";\n"},
		{Path: "src/new.ts", Added: true, Patch: "@@ -0,0 +1,10 @@\n"},
		{Path: "src/old.ts", Deleted: true, Patch: "@@ -1,4 +0,0 @@\n"},
		{Path: "src/renamed.ts", PrevFilePath: "src/before.ts", Renamed: true},
		{Path: "src/copy.ts", PrevFilePath: "src/original.ts", Added: true},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Unexpected Results (-want +got):\n%s", diff)
	}
	if res.Page.NextURL != "cursor_files_2" {
		t.Errorf("Want next page token %q, got %q", "cursor_files_2", res.Page.NextURL)
	}
}

func TestGitCompareChanges(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/compare/main...9a41f0c3/files").
		MatchParam("pageToken", "cursor_files_1").
		Reply(200).
		SetHeaders(mockHeaders).
		File("testdata/commit_files.json")

	client := NewDefault()
	got, _, err := client.Git.CompareChanges(context.Background(), "acme/rocket", "main", "9a41f0c3", scm.ListOptions{URL: "cursor_files_1"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 5 || got[0].Path != "src/telemetry.ts" {
		t.Errorf("Unexpected changes: %+v", got)
	}
}

func TestGitCompareChanges_NotFound(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/compare/a...b/files").
		Reply(404).
		JSON(map[string]interface{}{"code": 5, "message": "unrelated histories"})

	client := NewDefault()
	got, res, err := client.Git.CompareChanges(context.Background(), "acme/rocket", "a", "b", scm.ListOptions{})
	if err == nil {
		t.Fatal("Expected error, got nil")
	}
	if got != nil {
		t.Errorf("Want nil changes on error, got %+v", got)
	}
	if res.Status != 404 {
		t.Errorf("Want HTTP 404, got %d", res.Status)
	}
}
