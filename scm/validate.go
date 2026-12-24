// Copyright 2026 StackGen Inc. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package scm

// PermissionStatus represents the outcome of a single credential permission check.
type PermissionStatus string

const (
	// PermissionYes indicates the credential has the requested permission.
	PermissionYes PermissionStatus = "yes"
	// PermissionNo indicates the credential lacks the requested permission.
	PermissionNo PermissionStatus = "no"
	// PermissionUnknown indicates the permission could not be determined.
	PermissionUnknown PermissionStatus = "unknown"
)

// ValidateCredentialsInput specifies the repository and options for validating
// SCM credentials without cloning the repository or leaving behind a pull request.
type ValidateCredentialsInput struct {
	// Repo is the provider-specific repository identifier.
	Repo string
	// BaseBranch is the target branch to validate against. When empty, the
	// repository's default branch is used.
	BaseBranch string
	// TempBranch is the temporary branch name used to probe push access.
	// When empty, or when the branch already exists on the remote, a unique
	// name is generated so an existing branch is never modified or deleted.
	TempBranch string
	// CheckPullRequest controls whether pull request creation permission is checked.
	CheckPullRequest bool
}

// ValidateCredentialsResult reports what the credentials are allowed to do on
// the repository.
type ValidateCredentialsResult struct {
	CanRead         PermissionStatus
	CanPush         PermissionStatus
	CanOpenPR       PermissionStatus
	DefaultBranch   string
	BaseBranchFound bool
	// DeleteErr records a best-effort cleanup error if deleting the temporary
	// probe branch failed. Callers can log it without failing validation.
	DeleteErr error
}
