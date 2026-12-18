// Copyright 2026 Drone.IO Inc. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package origin

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/drone/go-scm/scm"
)

type repositoryService struct {
	client *wrapper
}

// Find returns a repository by name.
func (s *repositoryService) Find(ctx context.Context, repo string) (*scm.Repository, *scm.Response, error) {
	path := fmt.Sprintf("repos/%s", repo)
	out := new(repository)
	res, err := s.client.do(ctx, "GET", path, nil, out)
	return convertRepository(out), res, err
}

// FindHook returns a repository hook.
func (s *repositoryService) FindHook(context.Context, string, string) (*scm.Hook, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}

// FindPerms returns repository permissions.
func (s *repositoryService) FindPerms(context.Context, string) (*scm.Perm, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}

// List returns a list of repositories accessible to the installation.
func (s *repositoryService) List(ctx context.Context, opts scm.ListOptions) ([]*scm.Repository, *scm.Response, error) {
	return s.listInstallationRepos(ctx, opts, "")
}

// ListV2 returns a list of repositories filtered by search term.
func (s *repositoryService) ListV2(ctx context.Context, opts scm.RepoListOptions) ([]*scm.Repository, *scm.Response, error) {
	filter := buildRepoFilter(opts.RepoSearchTerm)
	return s.listInstallationRepos(ctx, opts.ListOptions, filter)
}

// ListNamespace is not supported by the Origin partner API.
func (s *repositoryService) ListNamespace(context.Context, string, scm.ListOptions) ([]*scm.Repository, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}

func (s *repositoryService) listInstallationRepos(ctx context.Context, opts scm.ListOptions, filter string) ([]*scm.Repository, *scm.Response, error) {
	path := "installation/repos"
	query := encodeListOptions(opts)
	if filter != "" {
		params := url.Values{}
		if query != "" {
			params, _ = url.ParseQuery(query)
		}
		params.Set("filter", filter)
		query = params.Encode()
	}
	if query != "" {
		path = path + "?" + query
	}

	out := new(repositoriesResponse)
	res, err := s.client.do(ctx, "GET", path, nil, out)
	if err != nil {
		return nil, res, err
	}
	setNextPageToken(res, out.NextPageToken)
	return convertRepositoryList(out.Repositories), res, nil
}

func buildRepoFilter(term scm.RepoSearchTerm) string {
	user := strings.TrimSpace(term.User)
	name := strings.TrimSpace(term.RepoName)
	if user != "" && name != "" {
		return user + "/" + name
	}
	if name != "" {
		return name
	}
	return user
}

// ListHooks returns a list of repository hooks.
func (s *repositoryService) ListHooks(context.Context, string, scm.ListOptions) ([]*scm.Hook, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}

// ListStatus returns a list of commit statuses mapped from Origin check runs.
func (s *repositoryService) ListStatus(ctx context.Context, repo, ref string, opts scm.ListOptions) ([]*scm.Status, *scm.Response, error) {
	path := fmt.Sprintf("repos/%s/commits/%s/check-runs", repo, ref)
	if query := encodeListOptions(opts); query != "" {
		path = path + "?" + query
	}
	out := new(checkRunsResponse)
	res, err := s.client.do(ctx, "GET", path, nil, out)
	if err != nil {
		return nil, res, err
	}
	setNextPageToken(res, out.NextPageToken)
	return convertCheckRunList(out.CheckRuns), res, nil
}

// CreateHook creates a new repository hook.
func (s *repositoryService) CreateHook(context.Context, string, *scm.HookInput) (*scm.Hook, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}

// CreateStatus creates or updates an Origin check run for the given commit SHA.
func (s *repositoryService) CreateStatus(ctx context.Context, repo, ref string, input *scm.StatusInput) (*scm.Status, *scm.Response, error) {
	key := input.Label
	if key == "" {
		key = "ci"
	}
	name := input.Title
	if name == "" {
		name = key
	}

	status, conclusion := convertFromState(input.State)
	now := time.Now().UTC()

	in := &postCheckRunRequest{
		HeadSha: ref,
		CheckSuite: checkSuiteInput{
			Key:        key,
			Name:       name,
			DetailsURL: input.Target,
			ExternalID: ref + "-" + key,
		},
		CheckRun: checkRunInput{
			Key:               key,
			Name:              name,
			Status:            status,
			Conclusion:        conclusion,
			DetailsURL:        input.Target,
			ExternalUpdatedAt: now,
			ExternalID:        ref + "-" + key,
		},
	}
	if status == "completed" {
		in.CheckRun.CompletedAt = &now
	}
	if input.Desc != "" {
		in.CheckRun.Output = &checkRunOutput{
			Title:   name,
			Summary: input.Desc,
		}
	}

	path := fmt.Sprintf("repos/%s/check-runs", repo)
	out := new(postCheckRunResponse)
	res, err := s.client.do(ctx, "POST", path, in, out)
	if err != nil {
		return nil, res, err
	}
	return convertCheckRun(out.CheckRun), res, nil
}

// UpdateHook updates an existing repository hook.
func (s *repositoryService) UpdateHook(context.Context, string, string, *scm.HookInput) (*scm.Hook, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}

// DeleteHook deletes a repository hook.
func (s *repositoryService) DeleteHook(context.Context, string, string) (*scm.Response, error) {
	return nil, scm.ErrNotSupported
}

// Origin API JSON models

type repository struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	FullName      string    `json:"fullName"`
	WebURL        string    `json:"webUrl"`
	Owner         repoOwner `json:"owner"`
	DefaultBranch string    `json:"defaultBranch"`
	Visibility    string    `json:"visibility"`
	CloneURL      string    `json:"cloneUrl"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

type repoOwner struct {
	Slug string `json:"slug"`
	ID   string `json:"id"`
	Type string `json:"type"`
}

type repositoriesResponse struct {
	Repositories  []*repository `json:"repositories"`
	NextPageToken string        `json:"nextPageToken"`
}

type postCheckRunRequest struct {
	HeadSha    string          `json:"headSha"`
	CheckSuite checkSuiteInput `json:"checkSuite"`
	CheckRun   checkRunInput   `json:"checkRun"`
}

type checkSuiteInput struct {
	Key        string `json:"key"`
	Name       string `json:"name"`
	DetailsURL string `json:"detailsUrl,omitempty"`
	ExternalID string `json:"externalId"`
}

type checkRunInput struct {
	Key               string          `json:"key"`
	Name              string          `json:"name"`
	Status            string          `json:"status"`
	Conclusion        string          `json:"conclusion,omitempty"`
	DetailsURL        string          `json:"detailsUrl,omitempty"`
	ExternalUpdatedAt time.Time       `json:"externalUpdatedAt"`
	CompletedAt       *time.Time      `json:"completedAt,omitempty"`
	ExternalID        string          `json:"externalId"`
	Output            *checkRunOutput `json:"output,omitempty"`
}

type checkRunOutput struct {
	Title   string `json:"title,omitempty"`
	Summary string `json:"summary,omitempty"`
}

type checkRun struct {
	ID         string          `json:"id"`
	Key        string          `json:"key"`
	Name       string          `json:"name"`
	Status     string          `json:"status"`
	Conclusion string          `json:"conclusion"`
	DetailsURL string          `json:"detailsUrl"`
	Output     *checkRunOutput `json:"output"`
}

type postCheckRunResponse struct {
	CheckRun *checkRun `json:"checkRun"`
	Outcome  string    `json:"outcome"`
}

type checkRunsResponse struct {
	CheckRuns     []*checkRun `json:"checkRuns"`
	NextPageToken string      `json:"nextPageToken"`
}

// Conversion helpers

func convertRepositoryList(from []*repository) []*scm.Repository {
	to := make([]*scm.Repository, 0, len(from))
	for _, r := range from {
		to = append(to, convertRepository(r))
	}
	return to
}

func convertRepository(from *repository) *scm.Repository {
	if from == nil {
		return nil
	}
	namespace := from.Owner.Slug
	name := from.Name
	if namespace == "" && from.FullName != "" {
		namespace, name = scm.Split(from.FullName)
	}
	return &scm.Repository{
		ID:         from.ID,
		Namespace:  namespace,
		Name:       name,
		Branch:     from.DefaultBranch,
		Private:    scm.ConvertPrivate(from.Visibility),
		Visibility: scm.ConvertVisibility(from.Visibility),
		Clone:      from.CloneURL,
		Link:       from.WebURL,
		Created:    from.CreatedAt,
		Updated:    from.UpdatedAt,
	}
}

func convertCheckRunList(from []*checkRun) []*scm.Status {
	to := make([]*scm.Status, 0, len(from))
	for _, r := range from {
		to = append(to, convertCheckRun(r))
	}
	return to
}

func convertCheckRun(from *checkRun) *scm.Status {
	if from == nil {
		return nil
	}
	var desc string
	if from.Output != nil {
		desc = from.Output.Summary
	}
	return &scm.Status{
		State:  convertState(from.Status, from.Conclusion),
		Label:  from.Key,
		Title:  from.Name,
		Desc:   desc,
		Target: from.DetailsURL,
	}
}

func convertState(status, conclusion string) scm.State {
	switch status {
	case "queued", "rerequested":
		return scm.StatePending
	case "in_progress":
		return scm.StateRunning
	case "failing":
		return scm.StateFailure
	case "completed":
		switch conclusion {
		case "success", "neutral", "skipped":
			return scm.StateSuccess
		case "cancelled":
			return scm.StateCanceled
		case "failure", "timed_out", "action_required", "stale":
			return scm.StateFailure
		default:
			return scm.StateUnknown
		}
	default:
		return scm.StateUnknown
	}
}

func convertFromState(from scm.State) (status, conclusion string) {
	switch from {
	case scm.StatePending:
		return "queued", ""
	case scm.StateRunning:
		return "in_progress", ""
	case scm.StateSuccess:
		return "completed", "success"
	case scm.StateCanceled:
		return "completed", "cancelled"
	case scm.StateFailure, scm.StateError:
		return "completed", "failure"
	default:
		return "queued", ""
	}
}
