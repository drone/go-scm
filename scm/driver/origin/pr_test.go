// Copyright 2026 Drone.IO Inc. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package origin

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/drone/go-scm/scm"
	"github.com/google/go-cmp/cmp"
	"github.com/h2non/gock"
)

func TestPullFind(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/pulls/17").
		Reply(200).
		SetHeaders(mockHeaders).
		File("testdata/pull.json")

	client := NewDefault()
	got, _, err := client.PullRequests.Find(context.Background(), "acme/rocket", 17)
	if err != nil {
		t.Fatal(err)
	}

	want := &scm.PullRequest{
		Number: 17,
		Title:  "Add launch telemetry",
		Body:   "Adds structured launch telemetry to the ignition path.",
		Sha:    "9a41f0c3d2b8e7f6a5c4d3e2f1b0a9c8d7e6f5a4",
		Source: "add-telemetry",
		Target: "main",
		Link:   "https://cursor.com/codebase/acme/rocket/pull/17",
		Closed: true,
		Merged: true,
		Merge:  "5c4d3e2f1a0b9c8d7e6f5a4b3c2d1e0f9a8b7c6d",
		Head: scm.Reference{
			Name: "add-telemetry",
			Path: "refs/heads/add-telemetry",
			Sha:  "9a41f0c3d2b8e7f6a5c4d3e2f1b0a9c8d7e6f5a4",
		},
		Base: scm.Reference{
			Name: "main",
			Path: "refs/heads/main",
			Sha:  "3b1f9c2d8a7e6f5049c8b7a6d5e4f3a2b1c0d9e8",
		},
		Author: scm.User{
			ID:    "user_01k2ja2000e0080000000000c3",
			Login: "jane",
			Name:  "Jane Doe",
			Email: "jane@acme.dev",
		},
		Created: time.Date(2026, 8, 1, 9, 30, 0, 0, time.UTC),
		Updated: time.Date(2026, 8, 2, 14, 45, 0, 0, time.UTC),
		Labels:  []scm.Label{{Name: "bug", Color: "d73a4a"}},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Unexpected Results (-want +got):\n%s", diff)
	}
}

func TestPullFind_InvalidNumber(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/pulls/17").
		Reply(200).
		JSON(map[string]interface{}{"number": "abc", "state": "open"})

	client := NewDefault()
	got, _, err := client.PullRequests.Find(context.Background(), "acme/rocket", 17)
	if err == nil {
		t.Fatal("Expected error for non-numeric pull request number, got nil")
	}
	if got != nil {
		t.Errorf("Want nil pull request on error, got %+v", got)
	}
}

func TestPullFind_NotFound(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/pulls/99").
		Reply(404).
		JSON(map[string]interface{}{"code": 5, "message": "pull request not found"})

	client := NewDefault()
	got, res, err := client.PullRequests.Find(context.Background(), "acme/rocket", 99)
	if err == nil {
		t.Fatal("Expected error, got nil")
	}
	if got != nil {
		t.Errorf("Want nil pull request on error, got %+v", got)
	}
	if res.Status != 404 {
		t.Errorf("Want HTTP 404, got %d", res.Status)
	}
}

func TestPullList(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/pulls").
		MatchParam("pageSize", "2").
		MatchParam("state", "all").
		Reply(200).
		SetHeaders(mockHeaders).
		File("testdata/pulls.json")

	client := NewDefault()
	got, res, err := client.PullRequests.List(context.Background(), "acme/rocket", scm.PullRequestListOptions{
		Size:   2,
		Open:   true,
		Closed: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("Want 2 pull requests, got %d", len(got))
	}
	if got[0].Number != 17 || !got[0].Draft || got[0].Author.Name != "Harness" || got[0].Author.ID != "app_01k2ja2000e0080000000000a1" {
		t.Errorf("Unexpected first pull request: %+v", got[0])
	}
	if got[1].Number != 18 || got[1].Author.Name != "Cursor" || got[1].Closed {
		t.Errorf("Unexpected second pull request: %+v", got[1])
	}
	if res.Page.NextURL != "cursor_pulls_2" {
		t.Errorf("Want next page token %q, got %q", "cursor_pulls_2", res.Page.NextURL)
	}
}

func TestPullList_ClosedOnly(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/pulls").
		MatchParam("state", "closed").
		Reply(200).
		File("testdata/pulls.json")

	client := NewDefault()
	if _, _, err := client.PullRequests.List(context.Background(), "acme/rocket", scm.PullRequestListOptions{Closed: true}); err != nil {
		t.Fatal(err)
	}
	if !gock.IsDone() {
		t.Error("Expected the closed-state request to be made")
	}
}

func TestPullListChanges(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/pulls/17/files").
		MatchParam("pageSize", "5").
		Reply(200).
		SetHeaders(mockHeaders).
		File("testdata/commit_files.json")

	client := NewDefault()
	got, res, err := client.PullRequests.ListChanges(context.Background(), "acme/rocket", 17, scm.ListOptions{Size: 5})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 5 || got[1].Path != "src/new.ts" || !got[1].Added {
		t.Errorf("Unexpected changes: %+v", got)
	}
	if res.Page.NextURL != "cursor_files_2" {
		t.Errorf("Want next page token %q, got %q", "cursor_files_2", res.Page.NextURL)
	}
}

func TestPullGetPRFileDiff_SecondPage(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/pulls/17/files").
		MatchParam("pageSize", "100").
		Reply(200).
		JSON(map[string]interface{}{
			"files":         []map[string]interface{}{{"filename": "a.go", "status": "modified"}},
			"nextPageToken": "page_2",
		})
	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/pulls/17/files").
		MatchParam("pageToken", "page_2").
		Reply(200).
		JSON(map[string]interface{}{
			"files": []map[string]interface{}{{"filename": "b.go", "status": "added", "patch": "@@ -0,0 +1 @@\n+x\n"}},
		})

	client := NewDefault()
	got, _, err := client.PullRequests.GetPRFileDiff(context.Background(), "acme/rocket", 17, "b.go")
	if err != nil {
		t.Fatal(err)
	}
	want := &scm.Change{Path: "b.go", Added: true, Patch: "@@ -0,0 +1 @@\n+x\n"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Unexpected Results (-want +got):\n%s", diff)
	}
}

func TestPullGetPRFileDiff_NotFound(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/pulls/17/files").
		Reply(200).
		JSON(map[string]interface{}{
			"files": []map[string]interface{}{{"filename": "a.go", "status": "modified"}},
		})

	client := NewDefault()
	got, _, err := client.PullRequests.GetPRFileDiff(context.Background(), "acme/rocket", 17, "missing.go")
	if !errors.Is(err, scm.ErrNotFound) {
		t.Fatalf("Want scm.ErrNotFound, got %v", err)
	}
	if got != nil {
		t.Errorf("Want nil change, got %+v", got)
	}
}

func TestPullListCommits(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/pulls/17/commits").
		Reply(200).
		SetHeaders(mockHeaders).
		File("testdata/commits.json")

	client := NewDefault()
	got, res, err := client.PullRequests.ListCommits(context.Background(), "acme/rocket", 17, scm.ListOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Message != "Add launch telemetry" {
		t.Errorf("Unexpected commits: %+v", got)
	}
	if res.Page.NextURL != "cursor_page_2" {
		t.Errorf("Want next page token %q, got %q", "cursor_page_2", res.Page.NextURL)
	}
}

func TestPullCreate(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Post("/v1/origin/repos/acme/rocket/pulls").
		JSON(map[string]string{
			"title": "Add launch telemetry",
			"body":  "Adds telemetry.",
			"head":  "add-telemetry",
			"base":  "main",
		}).
		Reply(200).
		SetHeaders(mockHeaders).
		File("testdata/pull.json")

	client := NewDefault()
	got, _, err := client.PullRequests.Create(context.Background(), "acme/rocket", &scm.PullRequestInput{
		Title:  "Add launch telemetry",
		Body:   "Adds telemetry.",
		Source: "add-telemetry",
		Target: "main",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Number != 17 {
		t.Errorf("Want pull request 17, got %d", got.Number)
	}
}

func TestPullClose(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Patch("/v1/origin/repos/acme/rocket/pulls/17").
		JSON(map[string]string{"state": "closed"}).
		Reply(200).
		SetHeaders(mockHeaders).
		File("testdata/pull.json")

	client := NewDefault()
	res, err := client.PullRequests.Close(context.Background(), "acme/rocket", 17)
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != 200 {
		t.Errorf("Want HTTP 200, got %d", res.Status)
	}
}

func TestPullMerge(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Post("/v1/origin/repos/acme/rocket/pulls/17/merge").
		JSON(map[string]interface{}{}).
		Reply(200).
		SetHeaders(mockHeaders).
		JSON(map[string]interface{}{"mergeCommitSha": "5c4d3e2f1a0b9c8d7e6f5a4b3c2d1e0f9a8b7c6d"})

	client := NewDefault()
	res, err := client.PullRequests.Merge(context.Background(), "acme/rocket", 17)
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != 200 {
		t.Errorf("Want HTTP 200, got %d", res.Status)
	}
}

func TestPullMerge_MirroredForbidden(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Post("/v1/origin/repos/acme/mirror/pulls/17/merge").
		Reply(403).
		JSON(map[string]interface{}{"code": 7, "message": "writes are not allowed on mirrored repositories"})

	client := NewDefault()
	res, err := client.PullRequests.Merge(context.Background(), "acme/mirror", 17)
	if err == nil {
		t.Fatal("Expected 403 error on mirrored repo, got nil")
	}
	if res.Status != 403 {
		t.Errorf("Want HTTP 403, got %d", res.Status)
	}
}

func TestPullComments_NotSupported(t *testing.T) {
	client := NewDefault()
	ctx := context.Background()

	if _, _, err := client.PullRequests.ListComments(ctx, "acme/rocket", 17, scm.ListOptions{}); !errors.Is(err, scm.ErrNotSupported) {
		t.Errorf("ListComments: want ErrNotSupported, got %v", err)
	}
	if _, _, err := client.PullRequests.CreateComment(ctx, "acme/rocket", 17, &scm.CommentInput{Body: "hi"}); !errors.Is(err, scm.ErrNotSupported) {
		t.Errorf("CreateComment: want ErrNotSupported, got %v", err)
	}
}
