// Copyright 2026 StackGen Inc. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package azure

import (
	"context"
	"net/http"
	"testing"

	"github.com/drone/go-scm/scm"
	"github.com/h2non/gock"
)

func TestValidateCredentialsFullAccess(t *testing.T) {
	defer gock.Off()

	gock.New("https://dev.azure.com").
		Get("/myorg/myproj/_apis/git/repositories/myrepo/refs").
		MatchParam("includeMyBranches", "true").
		MatchParam("api-version", "6.0").
		Reply(200).
		JSON(map[string]any{
			"count": 1,
			"value": []map[string]any{
				{"name": "refs/heads/main", "objectId": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
			},
		})

	// Create temporary branch
	gock.New("https://dev.azure.com").
		Post("/myorg/myproj/_apis/git/repositories/myrepo/refs").
		MatchParam("api-version", "6.0").
		Reply(200).
		JSON(map[string]any{
			"count": 1,
			"value": []map[string]any{
				{"name": "refs/heads/stackgen_val", "success": true, "updateStatus": "succeeded"},
			},
		})

	// Delete temporary branch
	gock.New("https://dev.azure.com").
		Post("/myorg/myproj/_apis/git/repositories/myrepo/refs").
		MatchParam("api-version", "6.0").
		Reply(200).
		JSON(map[string]any{
			"count": 1,
			"value": []map[string]any{
				{"name": "refs/heads/stackgen_val", "success": true, "updateStatus": "succeeded"},
			},
		})

	// PR probe with non-existent source branch -> 400 means authorized
	gock.New("https://dev.azure.com").
		Post("/myorg/myproj/_apis/git/repositories/myrepo/pullrequests").
		MatchParam("api-version", "6.0").
		Reply(400).
		JSON(map[string]any{
			"message": "TF401181: The source branch does not exist.",
		})

	client := NewDefault("myorg", "myproj")
	got, _, err := client.Repositories.ValidateCredentials(context.Background(), &scm.ValidateCredentialsInput{
		Repo:             "myrepo",
		BaseBranch:       "main",
		TempBranch:       "stackgen_val",
		CheckPullRequest: true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.CanRead != scm.PermissionYes || got.CanPush != scm.PermissionYes || got.CanOpenPR != scm.PermissionYes {
		t.Fatalf("expected all yes, got %+v", got)
	}
	if !got.BaseBranchFound || got.DefaultBranch != "main" {
		t.Fatalf("expected BaseBranchFound=true DefaultBranch=main, got %+v", got)
	}
	if got.DeleteErr != nil {
		t.Fatalf("expected nil DeleteErr, got %v", got.DeleteErr)
	}
	if !gock.IsDone() {
		t.Fatalf("expected all mocks to be called")
	}
}

func TestValidateCredentialsReadOnlyHTTP200UpdateFailure(t *testing.T) {
	defer gock.Off()

	gock.New("https://dev.azure.com").
		Get("/myorg/myproj/_apis/git/repositories/myrepo/refs").
		MatchParam("includeMyBranches", "true").
		MatchParam("api-version", "6.0").
		Reply(200).
		JSON(map[string]any{
			"count": 1,
			"value": []map[string]any{
				{"name": "refs/heads/main", "objectId": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
			},
		})

	// Azure DevOps returns HTTP 200 with success=false for read-only tokens
	gock.New("https://dev.azure.com").
		Post("/myorg/myproj/_apis/git/repositories/myrepo/refs").
		MatchParam("api-version", "6.0").
		Reply(200).
		JSON(map[string]any{
			"count": 1,
			"value": []map[string]any{
				{"name": "refs/heads/stackgen_val", "success": false, "updateStatus": "writePermissionRequired"},
			},
		})

	client := NewDefault("myorg", "myproj")
	got, _, err := client.Repositories.ValidateCredentials(context.Background(), &scm.ValidateCredentialsInput{
		Repo:             "myrepo",
		BaseBranch:       "main",
		TempBranch:       "stackgen_val",
		CheckPullRequest: true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.CanRead != scm.PermissionYes {
		t.Fatalf("expected CanRead=yes, got %s", got.CanRead)
	}
	if got.CanPush != scm.PermissionNo {
		t.Fatalf("expected CanPush=no, got %s", got.CanPush)
	}
	if got.CanOpenPR != scm.PermissionUnknown {
		t.Fatalf("expected CanOpenPR=unknown when push fails, got %s", got.CanOpenPR)
	}
}

func TestValidateCredentialsPushOnlyNoPRPermission(t *testing.T) {
	defer gock.Off()

	gock.New("https://dev.azure.com").
		Get("/myorg/myproj/_apis/git/repositories/myrepo/refs").
		MatchParam("includeMyBranches", "true").
		MatchParam("api-version", "6.0").
		Reply(200).
		JSON(map[string]any{
			"count": 1,
			"value": []map[string]any{
				{"name": "refs/heads/main", "objectId": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
			},
		})

	gock.New("https://dev.azure.com").
		Post("/myorg/myproj/_apis/git/repositories/myrepo/refs").
		MatchParam("api-version", "6.0").
		Reply(200).
		JSON(map[string]any{
			"count": 1,
			"value": []map[string]any{
				{"name": "refs/heads/stackgen_val", "success": true, "updateStatus": "succeeded"},
			},
		})

	gock.New("https://dev.azure.com").
		Post("/myorg/myproj/_apis/git/repositories/myrepo/refs").
		MatchParam("api-version", "6.0").
		Reply(200).
		JSON(map[string]any{
			"count": 1,
			"value": []map[string]any{
				{"name": "refs/heads/stackgen_val", "success": true, "updateStatus": "succeeded"},
			},
		})

	gock.New("https://dev.azure.com").
		Post("/myorg/myproj/_apis/git/repositories/myrepo/pullrequests").
		MatchParam("api-version", "6.0").
		Reply(http.StatusForbidden).
		JSON(map[string]any{
			"message": "TF401027: You need the Git 'PullRequestContribute' permission.",
		})

	client := NewDefault("myorg", "myproj")
	got, _, err := client.Repositories.ValidateCredentials(context.Background(), &scm.ValidateCredentialsInput{
		Repo:             "myrepo",
		BaseBranch:       "main",
		TempBranch:       "stackgen_val",
		CheckPullRequest: true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.CanRead != scm.PermissionYes || got.CanPush != scm.PermissionYes || got.CanOpenPR != scm.PermissionNo {
		t.Fatalf("expected read=yes push=yes pr=no, got %+v", got)
	}
}

func TestValidateCredentialsDirectPushSkipsPRProbe(t *testing.T) {
	defer gock.Off()

	gock.New("https://dev.azure.com").
		Get("/myorg/myproj/_apis/git/repositories/myrepo/refs").
		MatchParam("includeMyBranches", "true").
		MatchParam("api-version", "6.0").
		Reply(200).
		JSON(map[string]any{
			"count": 1,
			"value": []map[string]any{
				{"name": "refs/heads/main", "objectId": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
			},
		})

	gock.New("https://dev.azure.com").
		Post("/myorg/myproj/_apis/git/repositories/myrepo/refs").
		MatchParam("api-version", "6.0").
		Times(2).
		Reply(200).
		JSON(map[string]any{
			"count": 1,
			"value": []map[string]any{
				{"name": "refs/heads/stackgen_val", "success": true, "updateStatus": "succeeded"},
			},
		})

	client := NewDefault("myorg", "myproj")
	got, _, err := client.Repositories.ValidateCredentials(context.Background(), &scm.ValidateCredentialsInput{
		Repo:             "myrepo",
		BaseBranch:       "main",
		TempBranch:       "stackgen_val",
		CheckPullRequest: false,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.CanPush != scm.PermissionYes || got.CanOpenPR != scm.PermissionUnknown {
		t.Fatalf("expected push=yes pr=unknown, got %+v", got)
	}
}

func TestValidateCredentialsEmptyBaseBranchResolvesDefault(t *testing.T) {
	defer gock.Off()

	gock.New("https://dev.azure.com").
		Get("/myorg/myproj/_apis/git/repositories/myrepo/refs").
		MatchParam("includeMyBranches", "true").
		MatchParam("api-version", "6.0").
		Reply(200).
		JSON(map[string]any{
			"count": 1,
			"value": []map[string]any{
				{"name": "refs/heads/trunk", "objectId": "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"},
			},
		})

	gock.New("https://dev.azure.com").
		Get("/myorg/myproj/_apis/git/repositories/myrepo").
		MatchParam("api-version", "6.0").
		Reply(200).
		JSON(map[string]any{
			"id":            "myrepo",
			"name":          "myrepo",
			"defaultBranch": "refs/heads/trunk",
		})

	gock.New("https://dev.azure.com").
		Post("/myorg/myproj/_apis/git/repositories/myrepo/refs").
		MatchParam("api-version", "6.0").
		Times(2).
		Reply(200).
		JSON(map[string]any{
			"count": 1,
			"value": []map[string]any{
				{"name": "refs/heads/stackgen_val", "success": true, "updateStatus": "succeeded"},
			},
		})

	client := NewDefault("myorg", "myproj")
	got, _, err := client.Repositories.ValidateCredentials(context.Background(), &scm.ValidateCredentialsInput{
		Repo:             "myrepo",
		BaseBranch:       "",
		TempBranch:       "stackgen_val",
		CheckPullRequest: false,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.BaseBranchFound || got.DefaultBranch != "trunk" || got.CanPush != scm.PermissionYes {
		t.Fatalf("expected default branch trunk with push=yes, got %+v", got)
	}
}

func TestValidateCredentialsUnauthorized(t *testing.T) {
	defer gock.Off()

	gock.New("https://dev.azure.com").
		Get("/myorg/myproj/_apis/git/repositories/myrepo/refs").
		MatchParam("includeMyBranches", "true").
		MatchParam("api-version", "6.0").
		Reply(http.StatusUnauthorized).
		JSON(map[string]any{"message": "TF400813: Unauthorized"})

	client := NewDefault("myorg", "myproj")
	got, res, err := client.Repositories.ValidateCredentials(context.Background(), &scm.ValidateCredentialsInput{
		Repo:       "myrepo",
		BaseBranch: "main",
	})
	if err == nil {
		t.Fatalf("expected error on 401")
	}
	if res == nil || res.Status != http.StatusUnauthorized {
		t.Fatalf("expected 401 response, got %+v", res)
	}
	if got.CanRead != scm.PermissionNo {
		t.Fatalf("expected CanRead=no, got %s", got.CanRead)
	}
}

func TestValidateCredentialsProjectRequired(t *testing.T) {
	client := NewDefault("myorg", "")
	_, _, err := client.Repositories.ValidateCredentials(context.Background(), &scm.ValidateCredentialsInput{
		Repo: "myrepo",
	})
	if err == nil {
		t.Fatalf("expected project required error")
	}
}

func TestValidateCredentialsDeleteFailureRecorded(t *testing.T) {
	defer gock.Off()

	gock.New("https://dev.azure.com").
		Get("/myorg/myproj/_apis/git/repositories/myrepo/refs").
		MatchParam("includeMyBranches", "true").
		MatchParam("api-version", "6.0").
		Reply(200).
		JSON(map[string]any{
			"count": 1,
			"value": []map[string]any{
				{"name": "refs/heads/main", "objectId": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
			},
		})

	gock.New("https://dev.azure.com").
		Post("/myorg/myproj/_apis/git/repositories/myrepo/refs").
		MatchParam("api-version", "6.0").
		Reply(200).
		JSON(map[string]any{
			"count": 1,
			"value": []map[string]any{
				{"name": "refs/heads/stackgen_val", "success": true, "updateStatus": "succeeded"},
			},
		})

	gock.New("https://dev.azure.com").
		Post("/myorg/myproj/_apis/git/repositories/myrepo/refs").
		MatchParam("api-version", "6.0").
		Reply(200).
		JSON(map[string]any{
			"count": 1,
			"value": []map[string]any{
				{"name": "refs/heads/stackgen_val", "success": false, "updateStatus": "rejectedByPolicy"},
			},
		})

	client := NewDefault("myorg", "myproj")
	got, _, err := client.Repositories.ValidateCredentials(context.Background(), &scm.ValidateCredentialsInput{
		Repo:             "myrepo",
		BaseBranch:       "main",
		TempBranch:       "stackgen_val",
		CheckPullRequest: false,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.CanPush != scm.PermissionYes {
		t.Fatalf("expected CanPush=yes, got %s", got.CanPush)
	}
	if got.DeleteErr == nil {
		t.Fatalf("expected DeleteErr to be recorded")
	}
}

func TestUniqueTempBranchAvoidsCollision(t *testing.T) {
	existing := []*scm.Reference{{Name: "main"}, {Name: "stackgen_fixed"}}
	got := uniqueTempBranch("stackgen_fixed", existing)
	if got == "stackgen_fixed" {
		t.Fatalf("expected suffixed branch name to avoid collision, got %q", got)
	}
}
