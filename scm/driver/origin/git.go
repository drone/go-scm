// Copyright 2026 Drone.IO Inc. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package origin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/drone/go-scm/scm"
)

type gitService struct {
	client *wrapper
}

// CreateBranch creates a branch pointing at an existing commit.
// Origin requires the full hex SHA of a commit in the repository.
func (s *gitService) CreateBranch(ctx context.Context, repo string, params *scm.ReferenceInput) (*scm.Response, error) {
	path := fmt.Sprintf("repos/%s/git/refs", repo)
	in := &createRefRequest{
		Ref: scm.ExpandRef(params.Name, "refs/heads"),
		Sha: params.Sha,
	}
	return s.client.do(ctx, "POST", path, in, nil)
}

// FindBranch returns a branch by name.
func (s *gitService) FindBranch(ctx context.Context, repo, name string) (*scm.Reference, *scm.Response, error) {
	path := fmt.Sprintf("repos/%s/git/ref/heads/%s", repo, escapePath(strings.TrimPrefix(name, "refs/heads/")))
	out := new(ref)
	res, err := s.client.do(ctx, "GET", path, nil, out)
	if err != nil {
		return nil, res, err
	}
	return convertRef(out), res, nil
}

// FindTag returns a tag by name. For annotated tags the returned Sha is
// the tag object SHA, matching the other drivers.
func (s *gitService) FindTag(ctx context.Context, repo, name string) (*scm.Reference, *scm.Response, error) {
	path := fmt.Sprintf("repos/%s/git/ref/tags/%s", repo, escapePath(strings.TrimPrefix(name, "refs/tags/")))
	out := new(ref)
	res, err := s.client.do(ctx, "GET", path, nil, out)
	if err != nil {
		return nil, res, err
	}
	return convertRef(out), res, nil
}

// ListBranches returns a page of branches in ascending name order.
func (s *gitService) ListBranches(ctx context.Context, repo string, opts scm.ListOptions) ([]*scm.Reference, *scm.Response, error) {
	path := fmt.Sprintf("repos/%s/branches", repo)
	if query := encodeListOptions(opts); query != "" {
		path = path + "?" + query
	}
	out := new(branchesResponse)
	res, err := s.client.do(ctx, "GET", path, nil, out)
	if err != nil {
		return nil, res, err
	}
	setNextPageToken(res, out.NextPageToken)
	return convertBranchList(out.Branches), res, nil
}

// ListBranchesV2 returns a page of branches. Origin's branch listing has no
// search parameter, so a search term is applied client-side to the page that
// was fetched. A filtered page can therefore hold fewer items than the page
// size while a next page token is still set.
func (s *gitService) ListBranchesV2(ctx context.Context, repo string, opts scm.BranchListOptions) ([]*scm.Reference, *scm.Response, error) {
	branches, res, err := s.ListBranches(ctx, repo, opts.PageListOptions)
	if err != nil || opts.SearchTerm == "" {
		return branches, res, err
	}
	term := strings.ToLower(opts.SearchTerm)
	filtered := make([]*scm.Reference, 0, len(branches))
	for _, b := range branches {
		if strings.Contains(strings.ToLower(b.Name), term) {
			filtered = append(filtered, b)
		}
	}
	return filtered, res, nil
}

// ListTags returns all tags. The matching-refs endpoint is not paginated.
func (s *gitService) ListTags(ctx context.Context, repo string, _ scm.ListOptions) ([]*scm.Reference, *scm.Response, error) {
	params := url.Values{}
	params.Set("ref", "tags/")
	path := fmt.Sprintf("repos/%s/git/matching-refs?%s", repo, params.Encode())
	out := refList{}
	res, err := s.client.do(ctx, "GET", path, nil, &out)
	if err != nil {
		return nil, res, err
	}
	return convertRefList(out), res, nil
}

// FindCommit returns a commit by SHA, branch, tag or symbolic ref such as
// HEAD. Origin keeps changed files on a separate endpoint, so the returned
// commit has no Files; use ListChanges for those.
func (s *gitService) FindCommit(ctx context.Context, repo, ref string) (*scm.Commit, *scm.Response, error) {
	path := fmt.Sprintf("repos/%s/commits/%s", repo, escapePath(ref))
	out := new(commit)
	res, err := s.client.do(ctx, "GET", path, nil, out)
	if err != nil {
		return nil, res, err
	}
	return convertCommit(out), res, nil
}

// ListCommits returns the first page of commits starting at opts.Ref (the
// default branch when empty), optionally limited to commits touching
// opts.Path. Origin paginates with opaque tokens, which scm.CommitListOptions
// has no field for, so opts.Page is ignored; the next page token is still
// reported in Response.Page.NextURL.
func (s *gitService) ListCommits(ctx context.Context, repo string, opts scm.CommitListOptions) ([]*scm.Commit, *scm.Response, error) {
	params := url.Values{}
	if opts.Ref != "" {
		params.Set("sha", opts.Ref)
	}
	if opts.Path != "" {
		params.Set("path", opts.Path)
	}
	if opts.Size != 0 {
		params.Set("pageSize", strconv.Itoa(opts.Size))
	}
	path := fmt.Sprintf("repos/%s/commits", repo)
	if query := params.Encode(); query != "" {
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

// ListChanges returns the files changed by a commit.
func (s *gitService) ListChanges(ctx context.Context, repo, ref string, opts scm.ListOptions) ([]*scm.Change, *scm.Response, error) {
	path := fmt.Sprintf("repos/%s/commits/%s/files", repo, escapePath(ref))
	return listFiles(ctx, s.client, path, opts)
}

// CompareChanges returns the files changed by target relative to the merge
// base of source and target. Origin requires refs that contain a "/" to be
// passed as SHAs.
func (s *gitService) CompareChanges(ctx context.Context, repo, source, target string, opts scm.ListOptions) ([]*scm.Change, *scm.Response, error) {
	path := fmt.Sprintf("repos/%s/compare/%s...%s/files", repo, escapePath(source), escapePath(target))
	return listFiles(ctx, s.client, path, opts)
}

// listFiles fetches one page of changed files from any Origin endpoint that
// returns a files array: commits, comparisons and pull requests.
func listFiles(ctx context.Context, client *wrapper, path string, opts scm.ListOptions) ([]*scm.Change, *scm.Response, error) {
	if query := encodeListOptions(opts); query != "" {
		path = path + "?" + query
	}
	out := new(filesResponse)
	res, err := client.do(ctx, "GET", path, nil, out)
	if err != nil {
		return nil, res, err
	}
	setNextPageToken(res, out.NextPageToken)
	return convertChangeList(out.Files), res, nil
}

// escapePath escapes each segment of a ref name while keeping the slashes,
// so "feature/my branch" becomes "feature/my%20branch".
func escapePath(name string) string {
	parts := strings.Split(name, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return strings.Join(parts, "/")
}

type createRefRequest struct {
	Ref string `json:"ref"`
	Sha string `json:"sha"`
}

type branchesResponse struct {
	Branches      []*branch `json:"branches"`
	NextPageToken string    `json:"nextPageToken"`
}

type branch struct {
	Name   string `json:"name"`
	Commit struct {
		Sha string `json:"sha"`
	} `json:"commit"`
}

type ref struct {
	Ref    string `json:"ref"`
	Object struct {
		Type string `json:"type"`
		Sha  string `json:"sha"`
	} `json:"object"`
}

type commit struct {
	Sha    string `json:"sha"`
	WebURL string `json:"webUrl"`
	Commit struct {
		Author    signature `json:"author"`
		Committer signature `json:"committer"`
		Message   string    `json:"message"`
	} `json:"commit"`
}

type signature struct {
	Name  string    `json:"name"`
	Email string    `json:"email"`
	Date  time.Time `json:"date"`
}

type commitsResponse struct {
	Commits       []*commit `json:"commits"`
	NextPageToken string    `json:"nextPageToken"`
}

type commitFile struct {
	Filename         string `json:"filename"`
	Status           string `json:"status"`
	PreviousFilename string `json:"previousFilename"`
	Patch            string `json:"patch"`
}

type filesResponse struct {
	Files         []*commitFile `json:"files"`
	NextPageToken string        `json:"nextPageToken"`
}

// refList decodes the matching-refs response. The Origin docs describe it
// both as a bare JSON array and as an object wrapping a "refs" array, so
// both shapes are accepted.
type refList []*ref

func (l *refList) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) > 0 && data[0] == '[' {
		return json.Unmarshal(data, (*[]*ref)(l))
	}
	wrapped := struct {
		Refs []*ref `json:"refs"`
	}{}
	if err := json.Unmarshal(data, &wrapped); err != nil {
		return err
	}
	*l = wrapped.Refs
	return nil
}

func convertBranchList(from []*branch) []*scm.Reference {
	to := []*scm.Reference{}
	for _, v := range from {
		to = append(to, convertBranch(v))
	}
	return to
}

func convertBranch(from *branch) *scm.Reference {
	return &scm.Reference{
		Name: from.Name,
		Path: scm.ExpandRef(from.Name, "refs/heads"),
		Sha:  from.Commit.Sha,
	}
}

func convertRefList(from []*ref) []*scm.Reference {
	to := []*scm.Reference{}
	for _, v := range from {
		to = append(to, convertRef(v))
	}
	return to
}

func convertRef(from *ref) *scm.Reference {
	return &scm.Reference{
		Name: scm.TrimRef(from.Ref),
		Path: from.Ref,
		Sha:  from.Object.Sha,
	}
}

func convertCommitList(from []*commit) []*scm.Commit {
	to := []*scm.Commit{}
	for _, v := range from {
		to = append(to, convertCommit(v))
	}
	return to
}

func convertCommit(from *commit) *scm.Commit {
	return &scm.Commit{
		Sha:     from.Sha,
		Message: from.Commit.Message,
		Link:    from.WebURL,
		Author: scm.Signature{
			Name:  from.Commit.Author.Name,
			Email: from.Commit.Author.Email,
			Date:  from.Commit.Author.Date,
		},
		Committer: scm.Signature{
			Name:  from.Commit.Committer.Name,
			Email: from.Commit.Committer.Email,
			Date:  from.Commit.Committer.Date,
		},
	}
}

func convertChangeList(from []*commitFile) []*scm.Change {
	to := []*scm.Change{}
	for _, v := range from {
		to = append(to, convertChange(v))
	}
	return to
}

// convertChange maps an Origin file status (added, removed, modified,
// renamed, copied) onto the scm.Change flags. A copied file is a new path,
// so it is reported as added.
func convertChange(from *commitFile) *scm.Change {
	return &scm.Change{
		Path:         from.Filename,
		PrevFilePath: from.PreviousFilename,
		Patch:        from.Patch,
		Added:        from.Status == "added" || from.Status == "copied",
		Deleted:      from.Status == "removed",
		Renamed:      from.Status == "renamed",
	}
}
