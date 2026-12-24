// Copyright 2026 StackGen Inc. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package azure

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/drone/go-scm/scm"
)

const cleanupTimeout = 10 * time.Second

type refUpdateResult struct {
	Value []struct {
		Name         string `json:"name"`
		Success      bool   `json:"success"`
		UpdateStatus string `json:"updateStatus"`
	} `json:"value"`
}

// ValidateCredentials checks read, push, and pull request permissions on an
// Azure DevOps repository without cloning it or leaving behind a pull request.
// This exists so callers can verify a Git configuration on large repositories
// without hitting HTTP timeouts or polluting the repository with closed PRs.
// Without it, callers must clone, commit, push, and open a real validation PR.
func (s *RepositoryService) ValidateCredentials(ctx context.Context, input *scm.ValidateCredentialsInput) (*scm.ValidateCredentialsResult, *scm.Response, error) {
	if s.client.project == "" {
		return nil, nil, ProjectRequiredError()
	}
	if input == nil || strings.TrimSpace(input.Repo) == "" {
		return nil, nil, fmt.Errorf("repository is required")
	}

	result := &scm.ValidateCredentialsResult{
		CanRead:   scm.PermissionUnknown,
		CanPush:   scm.PermissionUnknown,
		CanOpenPR: scm.PermissionUnknown,
	}

	branches, res, err := s.client.Git.ListBranches(ctx, input.Repo, scm.ListOptions{})
	if err != nil {
		if res != nil && (res.Status == http.StatusUnauthorized || res.Status == http.StatusForbidden || res.Status == http.StatusNotFound) {
			result.CanRead = scm.PermissionNo
		}
		return result, res, err
	}
	result.CanRead = scm.PermissionYes

	if len(branches) == 0 {
		return result, res, nil
	}

	targetBranch, baseSHA, res, err := s.resolveBaseBranch(ctx, input.Repo, input.BaseBranch, branches)
	if err != nil {
		return result, res, err
	}
	result.DefaultBranch = targetBranch
	if baseSHA == "" {
		return result, res, nil
	}
	result.BaseBranchFound = true

	tempBranch := uniqueTempBranch(input.TempBranch, branches)
	canPush, deleteErr, pushRes, err := s.probePush(ctx, input.Repo, tempBranch, baseSHA)
	if err != nil {
		return result, pushRes, err
	}
	result.CanPush = canPush
	result.DeleteErr = deleteErr
	if canPush == scm.PermissionNo {
		return result, pushRes, nil
	}

	if !input.CheckPullRequest {
		return result, pushRes, nil
	}

	canOpenPR, prRes := s.probePullRequest(ctx, input.Repo, targetBranch)
	result.CanOpenPR = canOpenPR
	return result, prRes, nil
}

// resolveBaseBranch locates the requested base branch and its commit SHA in
// branches. When baseBranch is empty, it looks up the repository's default
// branch via Repositories.Find so callers with an empty target branch still
// validate against the real default branch.
func (s *RepositoryService) resolveBaseBranch(ctx context.Context, repo, baseBranch string, branches []*scm.Reference) (string, string, *scm.Response, error) {
	target := baseBranch
	if target == "" {
		repository, res, err := s.Find(ctx, repo)
		if err != nil {
			return "", "", res, err
		}
		target = repository.Branch
	}
	for _, b := range branches {
		if b.Name == target {
			return target, b.Sha, nil, nil
		}
	}
	return target, "", nil, nil
}

// probePush creates a temporary branch at baseSHA through the Azure DevOps
// update-refs API and deletes it immediately. Azure DevOps returns HTTP 200
// even when a ref update fails, so the response body's success and updateStatus
// fields are inspected.
func (s *RepositoryService) probePush(ctx context.Context, repo, branch, baseSHA string) (scm.PermissionStatus, error, *scm.Response, error) {
	endpoint := fmt.Sprintf("%s/%s/_apis/git/repositories/%s/refs?api-version=6.0", s.client.owner, s.client.project, repo)
	in := make(crudBranch, 1)
	in[0].Name = scm.ExpandRef(branch, "refs/heads")
	in[0].OldObjectID = scm.EmptyCommit
	in[0].NewObjectID = baseSHA

	out := new(refUpdateResult)
	res, err := s.client.do(ctx, http.MethodPost, endpoint, in, out)
	if err != nil {
		if res != nil && (res.Status == http.StatusUnauthorized || res.Status == http.StatusForbidden) {
			return scm.PermissionNo, nil, res, nil
		}
		return scm.PermissionUnknown, nil, res, err
	}

	if len(out.Value) == 0 || !out.Value[0].Success {
		return scm.PermissionNo, nil, res, nil
	}

	deleteErr := s.deleteTempBranch(ctx, repo, branch, baseSHA)
	return scm.PermissionYes, deleteErr, res, nil
}

// deleteTempBranch removes the temporary branch created by probePush using a
// detached context so cleanup still runs if the caller cancels the request.
func (s *RepositoryService) deleteTempBranch(ctx context.Context, repo, branch, sha string) error {
	cleanCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
	defer cancel()

	endpoint := fmt.Sprintf("%s/%s/_apis/git/repositories/%s/refs?api-version=6.0", s.client.owner, s.client.project, repo)
	in := make(crudBranch, 1)
	in[0].Name = scm.ExpandRef(branch, "refs/heads")
	in[0].OldObjectID = sha
	in[0].NewObjectID = scm.EmptyCommit

	out := new(refUpdateResult)
	_, err := s.client.do(cleanCtx, http.MethodPost, endpoint, in, out)
	if err != nil {
		return fmt.Errorf("delete temporary branch %q: %w", branch, err)
	}
	for _, u := range out.Value {
		if !u.Success {
			return fmt.Errorf("delete temporary branch %q: %s", branch, u.UpdateStatus)
		}
	}
	return nil
}

// probePullRequest sends a create-PR request from a non-existent source branch
// to targetBranch. A 401/403 means the token cannot create PRs; a 400/404/422
// means the token passed authorization and failed only because the source
// branch does not exist. If a PR is unexpectedly created, it is abandoned
// immediately.
func (s *RepositoryService) probePullRequest(ctx context.Context, repo, targetBranch string) (scm.PermissionStatus, *scm.Response) {
	probeBranch := "stackgen-probe-" + randomHex(8)
	created, res, err := s.client.PullRequests.Create(ctx, repo, &scm.PullRequestInput{
		Title:  "[skip ci] StackGen permission check",
		Body:   "Permission probe",
		Source: probeBranch,
		Target: targetBranch,
	})
	if err == nil {
		if created != nil && created.Number > 0 {
			cleanCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
			defer cancel()
			_, _ = s.client.PullRequests.Close(cleanCtx, repo, created.Number)
		}
		return scm.PermissionYes, res
	}
	if res == nil {
		return scm.PermissionUnknown, nil
	}
	switch res.Status {
	case http.StatusUnauthorized, http.StatusForbidden:
		return scm.PermissionNo, res
	case http.StatusBadRequest, http.StatusNotFound, http.StatusUnprocessableEntity:
		return scm.PermissionYes, res
	default:
		return scm.PermissionUnknown, res
	}
}

func uniqueTempBranch(preferred string, existing []*scm.Reference) string {
	candidate := strings.TrimSpace(preferred)
	if candidate == "" {
		return "stackgen-validate-" + randomHex(8)
	}
	taken := make(map[string]bool, len(existing))
	for _, b := range existing {
		taken[b.Name] = true
	}
	if !taken[candidate] {
		return candidate
	}
	return candidate + "-" + randomHex(6)
}

func randomHex(n int) string {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}
