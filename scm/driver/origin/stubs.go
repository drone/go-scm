// Copyright 2026 Drone.IO Inc. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package origin

import (
	"context"

	"github.com/drone/go-scm/scm"
)

// Stubs for services that Origin does not support. Each returns
// scm.ErrNotSupported.

// Pull request comments and reactions are not supported: Origin identifies
// them with opaque string IDs, but scm.Comment and these methods use int IDs.
func (s *pullService) FindComment(context.Context, string, int, int) (*scm.Comment, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *pullService) ListComments(context.Context, string, int, scm.ListOptions) ([]*scm.Comment, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *pullService) CreateComment(context.Context, string, int, *scm.CommentInput) (*scm.Comment, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *pullService) EditComment(context.Context, string, int, int, *scm.CommentInput) (*scm.Comment, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *pullService) DeleteComment(context.Context, string, int, int) (*scm.Response, error) {
	return nil, scm.ErrNotSupported
}
func (s *pullService) AddReaction(context.Context, string, int, int, *scm.ReactionInput) (*scm.Reaction, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *pullService) DeleteReaction(context.Context, string, int, int, string) (*scm.Response, error) {
	return nil, scm.ErrNotSupported
}

type organizationService struct{ client *wrapper }

func (s *organizationService) Find(context.Context, string) (*scm.Organization, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *organizationService) FindMembership(context.Context, string, string) (*scm.Membership, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *organizationService) List(context.Context, scm.ListOptions) ([]*scm.Organization, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}

type issueService struct{ client *wrapper }

func (s *issueService) Find(context.Context, string, int) (*scm.Issue, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *issueService) FindComment(context.Context, string, int, int) (*scm.Comment, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *issueService) List(context.Context, string, scm.IssueListOptions) ([]*scm.Issue, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *issueService) ListComments(context.Context, string, int, scm.ListOptions) ([]*scm.Comment, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *issueService) Create(context.Context, string, *scm.IssueInput) (*scm.Issue, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *issueService) CreateComment(context.Context, string, int, *scm.CommentInput) (*scm.Comment, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *issueService) EditComment(context.Context, string, int, int, *scm.CommentInput) (*scm.Comment, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *issueService) DeleteComment(context.Context, string, int, int) (*scm.Response, error) {
	return nil, scm.ErrNotSupported
}
func (s *issueService) AddReaction(context.Context, string, int, int, *scm.ReactionInput) (*scm.Reaction, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *issueService) DeleteReaction(context.Context, string, int, int, string) (*scm.Response, error) {
	return nil, scm.ErrNotSupported
}
func (s *issueService) Close(context.Context, string, int) (*scm.Response, error) {
	return nil, scm.ErrNotSupported
}
func (s *issueService) Lock(context.Context, string, int) (*scm.Response, error) {
	return nil, scm.ErrNotSupported
}
func (s *issueService) Unlock(context.Context, string, int) (*scm.Response, error) {
	return nil, scm.ErrNotSupported
}

type milestoneService struct{ client *wrapper }

func (s *milestoneService) Find(context.Context, string, int) (*scm.Milestone, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *milestoneService) List(context.Context, string, scm.MilestoneListOptions) ([]*scm.Milestone, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *milestoneService) Create(context.Context, string, *scm.MilestoneInput) (*scm.Milestone, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *milestoneService) Update(context.Context, string, int, *scm.MilestoneInput) (*scm.Milestone, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *milestoneService) Delete(context.Context, string, int) (*scm.Response, error) {
	return nil, scm.ErrNotSupported
}

type releaseService struct{ client *wrapper }

func (s *releaseService) Find(context.Context, string, int) (*scm.Release, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *releaseService) FindByTag(context.Context, string, string) (*scm.Release, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *releaseService) List(context.Context, string, scm.ReleaseListOptions) ([]*scm.Release, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *releaseService) Create(context.Context, string, *scm.ReleaseInput) (*scm.Release, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *releaseService) Update(context.Context, string, int, *scm.ReleaseInput) (*scm.Release, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *releaseService) UpdateByTag(context.Context, string, string, *scm.ReleaseInput) (*scm.Release, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *releaseService) Delete(context.Context, string, int) (*scm.Response, error) {
	return nil, scm.ErrNotSupported
}
func (s *releaseService) DeleteByTag(context.Context, string, string) (*scm.Response, error) {
	return nil, scm.ErrNotSupported
}

type reviewService struct{ client *wrapper }

func (s *reviewService) Find(context.Context, string, int, int) (*scm.Review, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *reviewService) List(context.Context, string, int, scm.ListOptions) ([]*scm.Review, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *reviewService) Create(context.Context, string, int, *scm.ReviewInput) (*scm.Review, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *reviewService) Delete(context.Context, string, int, int) (*scm.Response, error) {
	return nil, scm.ErrNotSupported
}

type userService struct{ client *wrapper }

func (s *userService) Find(context.Context) (*scm.User, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *userService) FindEmail(context.Context) (string, *scm.Response, error) {
	return "", nil, scm.ErrNotSupported
}
func (s *userService) FindLogin(context.Context, string) (*scm.User, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
func (s *userService) ListEmail(context.Context, scm.ListOptions) ([]*scm.Email, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}
