// Copyright 2026 Drone.IO Inc. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package origin

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/drone/go-scm/scm"
)

// maxDiffPageSize is Origin's maximum pageSize; used when walking a pull
// request's changed files to minimise the number of pages fetched.
const maxDiffPageSize = 100

type pullService struct {
	client *wrapper
}

// Find returns a pull request by number.
func (s *pullService) Find(ctx context.Context, repo string, number int) (*scm.PullRequest, *scm.Response, error) {
	path := fmt.Sprintf("repos/%s/pulls/%d", repo, number)
	out := new(pullRequest)
	res, err := s.client.do(ctx, "GET", path, nil, out)
	if err != nil {
		return nil, res, err
	}
	pr, err := convertPullRequest(out)
	if err != nil {
		return nil, res, err
	}
	return pr, res, nil
}

// List returns the first page of pull requests. Origin paginates with opaque
// tokens that scm.PullRequestListOptions has no field for, so opts.Page is
// ignored; the next page token is reported in Response.Page.NextURL.
func (s *pullService) List(ctx context.Context, repo string, opts scm.PullRequestListOptions) ([]*scm.PullRequest, *scm.Response, error) {
	params := url.Values{}
	if opts.Size != 0 {
		params.Set("pageSize", strconv.Itoa(opts.Size))
	}
	if opts.Open && opts.Closed {
		params.Set("state", "all")
	} else if opts.Closed {
		params.Set("state", "closed")
	}
	path := fmt.Sprintf("repos/%s/pulls", repo)
	if query := params.Encode(); query != "" {
		path = path + "?" + query
	}
	out := new(pullRequestsResponse)
	res, err := s.client.do(ctx, "GET", path, nil, out)
	if err != nil {
		return nil, res, err
	}
	setNextPageToken(res, out.NextPageToken)
	prs, err := convertPullRequestList(out.PullRequests)
	if err != nil {
		return nil, res, err
	}
	return prs, res, nil
}

// ListChanges returns the files changed by a pull request.
func (s *pullService) ListChanges(ctx context.Context, repo string, number int, opts scm.ListOptions) ([]*scm.Change, *scm.Response, error) {
	path := fmt.Sprintf("repos/%s/pulls/%d/files", repo, number)
	return listFiles(ctx, s.client, path, opts)
}

// GetPRFileDiff returns the change for a single file in a pull request.
// Origin has no per-file endpoint, but the changed-file list carries each
// patch inline, so this walks the pages until the file is found.
func (s *pullService) GetPRFileDiff(ctx context.Context, repo string, prNumber int, path string) (*scm.Change, *scm.Response, error) {
	opts := scm.ListOptions{Size: maxDiffPageSize}
	for {
		changes, res, err := s.ListChanges(ctx, repo, prNumber, opts)
		if err != nil {
			return nil, res, err
		}
		for _, change := range changes {
			if change.Path == path || change.PrevFilePath == path {
				return change, res, nil
			}
		}
		if res.Page.NextURL == "" {
			return nil, res, scm.ErrNotFound
		}
		opts.URL = res.Page.NextURL
	}
}

// ListCommits returns the commits in a pull request.
func (s *pullService) ListCommits(ctx context.Context, repo string, number int, opts scm.ListOptions) ([]*scm.Commit, *scm.Response, error) {
	path := fmt.Sprintf("repos/%s/pulls/%d/commits", repo, number)
	if query := encodeListOptions(opts); query != "" {
		path = path + "?" + query
	}
	out := new(commitsResponse)
	res, err := s.client.do(ctx, "GET", path, nil, out)
	if err != nil {
		return nil, res, err
	}
	setNextPageToken(res, out.NextPageToken)
	return convertCommitList(out.Commits), res, nil
}

// Create opens a pull request from one branch into another branch of the
// same repository. Origin has no forks.
func (s *pullService) Create(ctx context.Context, repo string, input *scm.PullRequestInput) (*scm.PullRequest, *scm.Response, error) {
	path := fmt.Sprintf("repos/%s/pulls", repo)
	in := &createPullRequest{
		Title: input.Title,
		Body:  input.Body,
		Head:  input.Source,
		Base:  input.Target,
	}
	out := new(pullRequest)
	res, err := s.client.do(ctx, "POST", path, in, out)
	if err != nil {
		return nil, res, err
	}
	pr, err := convertPullRequest(out)
	if err != nil {
		return nil, res, err
	}
	return pr, res, nil
}

// Close closes a pull request without merging it.
func (s *pullService) Close(ctx context.Context, repo string, number int) (*scm.Response, error) {
	path := fmt.Sprintf("repos/%s/pulls/%d", repo, number)
	in := &updatePullRequest{State: "closed"}
	return s.client.do(ctx, "PATCH", path, in, nil)
}

// Merge merges a pull request using the repository's default merge method.
// Origin rejects merges on mirrored repositories with HTTP 403.
func (s *pullService) Merge(ctx context.Context, repo string, number int) (*scm.Response, error) {
	path := fmt.Sprintf("repos/%s/pulls/%d/merge", repo, number)
	return s.client.do(ctx, "POST", path, &mergePullRequest{}, nil)
}

type pullRequestsResponse struct {
	PullRequests  []*pullRequest `json:"pullRequests"`
	NextPageToken string         `json:"nextPageToken"`
}

type pullRequest struct {
	ID string `json:"id"`
	// Number is a JSON string under Origin's 64-bit integer convention.
	// json.Number accepts both a quoted and a bare number.
	Number         json.Number `json:"number"`
	State          string      `json:"state"`
	Draft          bool        `json:"draft"`
	Merged         bool        `json:"merged"`
	Title          string      `json:"title"`
	Body           string      `json:"body"`
	Head           pullSide    `json:"head"`
	Base           pullSide    `json:"base"`
	Author         actor       `json:"author"`
	CreatedAt      time.Time   `json:"createdAt"`
	UpdatedAt      time.Time   `json:"updatedAt"`
	MergeCommitSha string      `json:"mergeCommitSha"`
	WebURL         string      `json:"webUrl"`
	Labels         []*label    `json:"labels"`
}

type pullSide struct {
	Ref string `json:"ref"`
	Sha string `json:"sha"`
}

// actor is the public principal that performed an action. Exactly one of
// the variants is set.
type actor struct {
	User *struct {
		ID          string `json:"id"`
		Email       string `json:"email"`
		DisplayName string `json:"displayName"`
		Handle      string `json:"handle"`
	} `json:"user"`
	App *struct {
		ID          string `json:"id"`
		DisplayName string `json:"displayName"`
	} `json:"app"`
	ServiceAccount *struct {
		ID          string `json:"id"`
		DisplayName string `json:"displayName"`
	} `json:"serviceAccount"`
}

type label struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

type createPullRequest struct {
	Title string `json:"title"`
	Body  string `json:"body,omitempty"`
	Head  string `json:"head"`
	Base  string `json:"base"`
}

type updatePullRequest struct {
	State string `json:"state,omitempty"`
}

// mergePullRequest has no required fields; Origin picks the repository's
// default merge method.
type mergePullRequest struct{}

func convertPullRequestList(from []*pullRequest) ([]*scm.PullRequest, error) {
	to := []*scm.PullRequest{}
	for _, v := range from {
		pr, err := convertPullRequest(v)
		if err != nil {
			return nil, err
		}
		to = append(to, pr)
	}
	return to, nil
}

// convertPullRequest maps an Origin pull request onto scm.PullRequest.
// Fork is left empty because Origin pull requests always come from a branch
// in the same repository. Ref is left empty because Origin documents only the
// pull/<number>/merge preview ref, which is not always prepared.
func convertPullRequest(from *pullRequest) (*scm.PullRequest, error) {
	number, err := strconv.Atoi(from.Number.String())
	if err != nil {
		return nil, fmt.Errorf("origin: invalid pull request number %q: %w", from.Number, err)
	}
	source := strings.TrimPrefix(from.Head.Ref, "refs/heads/")
	target := strings.TrimPrefix(from.Base.Ref, "refs/heads/")
	var labels []scm.Label
	for _, l := range from.Labels {
		labels = append(labels, scm.Label{Name: l.Name, Color: l.Color})
	}
	return &scm.PullRequest{
		Number: number,
		Title:  from.Title,
		Body:   from.Body,
		Sha:    from.Head.Sha,
		Source: source,
		Target: target,
		Link:   from.WebURL,
		Draft:  from.Draft,
		Closed: from.State != "open",
		Merged: from.Merged,
		Merge:  from.MergeCommitSha,
		Head: scm.Reference{
			Name: source,
			Path: scm.ExpandRef(source, "refs/heads"),
			Sha:  from.Head.Sha,
		},
		Base: scm.Reference{
			Name: target,
			Path: scm.ExpandRef(target, "refs/heads"),
			Sha:  from.Base.Sha,
		},
		Author:  convertActor(from.Author),
		Created: from.CreatedAt,
		Updated: from.UpdatedAt,
		Labels:  labels,
	}, nil
}

func convertActor(from actor) scm.User {
	switch {
	case from.User != nil:
		return scm.User{
			ID:    from.User.ID,
			Login: from.User.Handle,
			Name:  from.User.DisplayName,
			Email: from.User.Email,
		}
	case from.App != nil:
		return scm.User{ID: from.App.ID, Name: from.App.DisplayName}
	case from.ServiceAccount != nil:
		return scm.User{ID: from.ServiceAccount.ID, Name: from.ServiceAccount.DisplayName}
	}
	return scm.User{}
}
