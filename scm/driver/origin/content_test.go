// Copyright 2026 Drone.IO Inc. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package origin

import (
	"context"
	"testing"

	"github.com/drone/go-scm/scm"
	"github.com/google/go-cmp/cmp"
	"github.com/h2non/gock"
)

const branchTip = "3b1f9c2d8a7e6f5049c8b7a6d5e4f3a2b1c0d9e8"

var jane = scm.Signature{Name: "Jane Doe", Email: "jane@acme.dev"}

func TestContentFind(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/contents").
		MatchParam("path", "src/telemetry.ts").
		MatchParam("ref", "main").
		Reply(200).
		SetHeaders(mockHeaders).
		File("testdata/content_file.json")

	client := NewDefault()
	got, _, err := client.Contents.Find(context.Background(), "acme/rocket", "src/telemetry.ts", "main")
	if err != nil {
		t.Fatal(err)
	}

	want := &scm.Content{
		Path:     "src/telemetry.ts",
		Data:     []byte("console.log(\"launch\");\n"),
		BlobID:   "c9d8e7f6a5b4c3d2e1f0a9b8c7d6e5f4a3b2c1d0",
		Size:     26,
		Encoding: "base64",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Unexpected Results (-want +got):\n%s", diff)
	}
}

func TestContentFind_InvalidBase64(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/contents").
		Reply(200).
		JSON(map[string]interface{}{"type": "file", "path": "a.txt", "content": "!!not base64!!"})

	client := NewDefault()
	got, _, err := client.Contents.Find(context.Background(), "acme/rocket", "a.txt", "")
	if err == nil {
		t.Fatal("Expected base64 error, got nil")
	}
	if got != nil {
		t.Errorf("Want nil content on error, got %+v", got)
	}
}

func TestContentFind_Directory(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/contents").
		Reply(200).
		File("testdata/content_dir.json")

	client := NewDefault()
	if _, _, err := client.Contents.Find(context.Background(), "acme/rocket", ".harness", ""); err == nil {
		t.Fatal("Expected error when Find targets a directory, got nil")
	}
}

func TestContentFind_NotFound(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/contents").
		Reply(404).
		JSON(map[string]interface{}{"code": 5, "message": "path not found"})

	client := NewDefault()
	got, res, err := client.Contents.Find(context.Background(), "acme/rocket", "missing.txt", "main")
	if err == nil {
		t.Fatal("Expected error, got nil")
	}
	if got != nil {
		t.Errorf("Want nil content on error, got %+v", got)
	}
	if res.Status != 404 {
		t.Errorf("Want HTTP 404, got %d", res.Status)
	}
}

func TestContentList(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/contents").
		MatchParam("path", ".harness").
		MatchParam("ref", "main").
		Reply(200).
		SetHeaders(mockHeaders).
		File("testdata/content_dir.json")

	client := NewDefault()
	got, _, err := client.Contents.List(context.Background(), "acme/rocket", ".harness", "main", scm.ListOptions{})
	if err != nil {
		t.Fatal(err)
	}

	want := []*scm.ContentInfo{
		{Path: ".harness/pipeline.yaml", BlobID: "c9d8e7f6a5b4c3d2e1f0a9b8c7d6e5f4a3b2c1d0", Kind: scm.ContentKindFile},
		{Path: ".harness/inputsets", BlobID: "b8a7c6d5e4f3a2b1c0d9e8f7a6b5c4d3e2f1a0b9", Kind: scm.ContentKindDirectory},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Unexpected Results (-want +got):\n%s", diff)
	}
}

// mockBranchTip registers the branch ref lookup that precedes every write.
func mockBranchTip() {
	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/git/ref/heads/feature/login").
		Reply(200).
		SetHeaders(mockHeaders).
		File("testdata/branch_ref.json")
}

func TestContentCreate(t *testing.T) {
	defer gock.Off()

	mockBranchTip()
	gock.New("https://api.cursor.com").
		Post("/v1/origin/repos/acme/rocket/git/commits:createFromFiles").
		JSON(map[string]interface{}{
			"targetBranch":    "feature/login",
			"expectedHeadSha": branchTip,
			"message":         "Add file",
			"author":          map[string]string{"name": "Jane Doe", "email": "jane@acme.dev"},
			"files": []map[string]interface{}{
				{"path": "docs/a.md", "content": "aGVsbG8=", "encoding": "base64"},
			},
		}).
		Reply(200).
		SetHeaders(mockHeaders).
		File("testdata/create_commit.json")

	client := NewDefault()
	res, err := client.Contents.Create(context.Background(), "acme/rocket", "docs/a.md", &scm.ContentParams{
		Branch:    "feature/login",
		Message:   "Add file",
		Data:      []byte("hello"),
		Signature: jane,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != 200 {
		t.Errorf("Want HTTP 200, got %d", res.Status)
	}
	if !gock.IsDone() {
		t.Error("Expected both the ref lookup and the commit to be called")
	}
}

func TestContentUpdate_SameRequestAsCreate(t *testing.T) {
	defer gock.Off()

	mockBranchTip()
	gock.New("https://api.cursor.com").
		Post("/v1/origin/repos/acme/rocket/git/commits:createFromFiles").
		JSON(map[string]interface{}{
			"targetBranch":    "feature/login",
			"expectedHeadSha": branchTip,
			"message":         "Update file",
			"author":          map[string]string{"name": "Jane Doe", "email": "jane@acme.dev"},
			"files": []map[string]interface{}{
				{"path": "docs/a.md", "content": "d29ybGQ=", "encoding": "base64"},
			},
		}).
		Reply(200).
		File("testdata/create_commit.json")

	client := NewDefault()
	_, err := client.Contents.Update(context.Background(), "acme/rocket", "docs/a.md", &scm.ContentParams{
		Branch:    "refs/heads/feature/login",
		Message:   "Update file",
		Data:      []byte("world"),
		BlobID:    "ignored",
		Signature: jane,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !gock.IsDone() {
		t.Error("Expected both the ref lookup and the commit to be called")
	}
}

func TestContentCreate_EmptyFile(t *testing.T) {
	defer gock.Off()

	mockBranchTip()
	gock.New("https://api.cursor.com").
		Post("/v1/origin/repos/acme/rocket/git/commits:createFromFiles").
		JSON(map[string]interface{}{
			"targetBranch":    "feature/login",
			"expectedHeadSha": branchTip,
			"message":         "Add empty file",
			"author":          map[string]string{"name": "Jane Doe", "email": "jane@acme.dev"},
			"files": []map[string]interface{}{
				{"path": ".gitkeep", "content": "", "encoding": "base64"},
			},
		}).
		Reply(200).
		File("testdata/create_commit.json")

	client := NewDefault()
	_, err := client.Contents.Create(context.Background(), "acme/rocket", ".gitkeep", &scm.ContentParams{
		Branch:    "feature/login",
		Message:   "Add empty file",
		Signature: jane,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !gock.IsDone() {
		t.Error("Expected the empty-file commit to be sent")
	}
}

func TestContentDelete(t *testing.T) {
	defer gock.Off()

	mockBranchTip()
	gock.New("https://api.cursor.com").
		Post("/v1/origin/repos/acme/rocket/git/commits:createFromFiles").
		JSON(map[string]interface{}{
			"targetBranch":    "feature/login",
			"expectedHeadSha": branchTip,
			"message":         "Remove file",
			"author":          map[string]string{"name": "Jane Doe", "email": "jane@acme.dev"},
			"files": []map[string]interface{}{
				{"path": "docs/a.md", "delete": true},
			},
		}).
		Reply(200).
		File("testdata/create_commit.json")

	client := NewDefault()
	_, err := client.Contents.Delete(context.Background(), "acme/rocket", "docs/a.md", &scm.ContentParams{
		Branch:    "feature/login",
		Message:   "Remove file",
		Signature: jane,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !gock.IsDone() {
		t.Error("Expected both the ref lookup and the commit to be called")
	}
}

func TestContentWrite_RequiresBranch(t *testing.T) {
	client := NewDefault()
	res, err := client.Contents.Create(context.Background(), "acme/rocket", "a.md", &scm.ContentParams{
		Message:   "m",
		Signature: jane,
	})
	if err == nil {
		t.Fatal("Expected error for empty branch, got nil")
	}
	if res != nil {
		t.Errorf("Want no response when no request was made, got %+v", res)
	}
}

func TestContentWrite_RequiresSignature(t *testing.T) {
	client := NewDefault()
	res, err := client.Contents.Create(context.Background(), "acme/rocket", "a.md", &scm.ContentParams{
		Branch:  "feature/login",
		Message: "m",
	})
	if err == nil {
		t.Fatal("Expected error for empty signature, got nil")
	}
	if res != nil {
		t.Errorf("Want no response when no request was made, got %+v", res)
	}
}

func TestContentWrite_MirroredForbidden(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket/git/ref/heads/feature/login").
		Reply(403).
		JSON(map[string]interface{}{"code": 7, "message": "writes are not allowed on mirrored repositories"})

	client := NewDefault()
	res, err := client.Contents.Create(context.Background(), "acme/rocket", "a.md", &scm.ContentParams{
		Branch:    "feature/login",
		Message:   "m",
		Signature: jane,
	})
	if err == nil {
		t.Fatal("Expected 403 error, got nil")
	}
	if res.Status != 403 {
		t.Errorf("Want HTTP 403, got %d", res.Status)
	}
}

func TestContentWrite_StopsWhenCommitRejected(t *testing.T) {
	defer gock.Off()

	mockBranchTip()
	gock.New("https://api.cursor.com").
		Post("/v1/origin/repos/acme/rocket/git/commits:createFromFiles").
		Reply(400).
		JSON(map[string]interface{}{"code": 9, "message": "branch has moved"})

	client := NewDefault()
	res, err := client.Contents.Create(context.Background(), "acme/rocket", "a.md", &scm.ContentParams{
		Branch:    "feature/login",
		Message:   "m",
		Signature: jane,
	})
	if err == nil {
		t.Fatal("Expected error when the branch moved, got nil")
	}
	if res.Status != 400 {
		t.Errorf("Want HTTP 400, got %d", res.Status)
	}
}
