// Copyright 2017 Drone.IO Inc. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package azure

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/drone/go-scm/scm"
	"github.com/drone/go-scm/scm/driver/internal/null"
)

// defaultPullPageSize is the page size used when the caller does not set one, so
// that the offset of later pages is known.
const defaultPullPageSize = 100

type pullService struct {
	*issueService
}

func (s *pullService) Find(ctx context.Context, repo string, number int) (*scm.PullRequest, *scm.Response, error) {
	// https://docs.microsoft.com/en-us/rest/api/azure/devops/git/pull-requests/get-pull-request?view=azure-devops-rest-6.0
	endpoint := fmt.Sprintf("%s/%s/_apis/git/repositories/%s/pullrequests/%d?api-version=6.0",
		s.client.owner, s.client.project, repo, number)
	out := new(pr)
	res, err := s.client.do(ctx, "GET", endpoint, nil, out)
	return convertPullRequest(out), res, err
}

// List returns the repository's pull requests, open ones unless opts says otherwise.
//
// Azure DevOps splits closed pull requests into completed and abandoned and cannot
// filter on both, so a closed-only list requests every pull request and drops the
// active ones. Such a page can hold fewer than opts.Size pull requests, or none,
// before the last page: use Response.Page.Next, which is 0 on the last page.
func (s *pullService) List(ctx context.Context, repo string, opts scm.PullRequestListOptions) ([]*scm.PullRequest, *scm.Response, error) {
	// https://docs.microsoft.com/en-us/rest/api/azure/devops/git/pull-requests/get-pull-requests?view=azure-devops-rest-6.0
	if s.client.project == "" {
		return nil, nil, ProjectRequiredError()
	}
	if opts.Page < 1 {
		opts.Page = 1
	}
	if opts.Size < 1 {
		opts.Size = defaultPullPageSize
	}
	endpoint := fmt.Sprintf("%s/%s/_apis/git/repositories/%s/pullrequests?%s",
		s.client.owner, s.client.project, repo, encodePullRequestListOptions(opts))
	out := new(prList)
	res, err := s.client.do(ctx, "GET", endpoint, nil, out)
	if err != nil {
		return nil, res, err
	}
	if len(out.Value) >= opts.Size {
		res.Page.Next = opts.Page + 1
	}
	to := []*scm.PullRequest{}
	for _, v := range out.Value {
		if opts.Closed && !opts.Open && v.Status == "active" {
			continue
		}
		to = append(to, convertPullRequest(v))
	}
	return to, res, nil
}

func (s *pullService) ListChanges(ctx context.Context, repo string, number int, opts scm.ListOptions) ([]*scm.Change, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}

func (s *pullService) GetPRFileDiff(ctx context.Context, repo string, prNumber int, path string) (*scm.Change, *scm.Response, error) {
	return nil, nil, scm.ErrNotSupported
}

func (s *pullService) ListCommits(ctx context.Context, repo string, number int, opts scm.ListOptions) ([]*scm.Commit, *scm.Response, error) {
	// https://docs.microsoft.com/en-us/rest/api/azure/devops/git/pull-request-commits/get-pull-request-commits?view=azure-devops-rest-6.0
	endpoint := fmt.Sprintf("%s/%s/_apis/git/repositories/%s/pullRequests/%d/commits?api-version=6.0",
		s.client.owner, s.client.project, repo, number)
	out := new(commitList)
	res, err := s.client.do(ctx, "GET", endpoint, nil, out)
	return convertCommitList(out.Value), res, err
}

func (s *pullService) Merge(ctx context.Context, repo string, number int) (*scm.Response, error) {
	return nil, scm.ErrNotSupported
}

// Update changes the title, description and target branch of a pull request.
// Empty input fields are left unchanged, and the source branch cannot be changed.
//
// Azure DevOps ignores the title and description in a request that changes the
// target, and rejects a target the pull request already has. The target is
// therefore compared first and changed in its own request, so an error can leave
// the target changed and the other fields not.
func (s *pullService) Update(ctx context.Context, repo string, number int, input *scm.PullRequestInput) (*scm.PullRequest, *scm.Response, error) {
	if s.client.project == "" {
		return nil, nil, ProjectRequiredError()
	}
	if input.Target != "" {
		out, res, err := s.retarget(ctx, repo, number, input.Target)
		if err != nil {
			return nil, res, err
		}
		if input.Title == "" && input.Body == "" {
			return out, res, nil
		}
	}
	return s.patch(ctx, repo, number, &prUpdateInput{
		Title:       input.Title,
		Description: input.Body,
	})
}

// retarget changes the target branch, unless the pull request already has it.
func (s *pullService) retarget(ctx context.Context, repo string, number int, target string) (*scm.PullRequest, *scm.Response, error) {
	current, res, err := s.Find(ctx, repo, number)
	if err != nil {
		return nil, res, err
	}
	ref := scm.ExpandRef(target, "refs/heads")
	if scm.ExpandRef(current.Target, "refs/heads") == ref {
		return current, res, nil
	}
	return s.patch(ctx, repo, number, &prUpdateInput{TargetRefName: ref})
}

func (s *pullService) patch(ctx context.Context, repo string, number int, in *prUpdateInput) (*scm.PullRequest, *scm.Response, error) {
	// https://docs.microsoft.com/en-us/rest/api/azure/devops/git/pull-requests/update?view=azure-devops-rest-6.0
	endpoint := fmt.Sprintf("%s/%s/_apis/git/repositories/%s/pullrequests/%d?api-version=6.0",
		s.client.owner, s.client.project, repo, number)
	out := new(pr)
	res, err := s.client.do(ctx, "PATCH", endpoint, in, out)
	if err != nil {
		return nil, res, err
	}
	return convertPullRequest(out), res, nil
}

func (s *pullService) Close(ctx context.Context, repo string, number int) (*scm.Response, error) {
	// https://docs.microsoft.com/en-us/rest/api/azure/devops/git/pull-requests/update?view=azure-devops-rest-6.0
	endpoint := fmt.Sprintf("%s/%s/_apis/git/repositories/%s/pullrequests/%d?api-version=6.0",
		s.client.owner, s.client.project, repo, number)
	data := map[string]string{"status": "abandoned"}
	res, err := s.client.do(ctx, "PATCH", endpoint, &data, nil)
	return res, err
}

func (s *pullService) Create(ctx context.Context, repo string, input *scm.PullRequestInput) (*scm.PullRequest, *scm.Response, error) {
	// https://docs.microsoft.com/en-us/rest/api/azure/devops/git/pull-requests/create?view=azure-devops-rest-6.0
	endpoint := fmt.Sprintf("%s/%s/_apis/git/repositories/%s/pullrequests?api-version=6.0", s.client.owner, s.client.project, repo)
	in := &prInput{
		Title:         input.Title,
		Description:   input.Body,
		SourceRefName: scm.ExpandRef(input.Source, "refs/heads"),
		TargetRefName: scm.ExpandRef(input.Target, "refs/heads"),
	}
	out := new(pr)
	res, err := s.client.do(ctx, "POST", endpoint, in, out)
	return convertPullRequest(out), res, err
}

type prInput struct {
	SourceRefName string `json:"sourceRefName"`
	TargetRefName string `json:"targetRefName"`
	Title         string `json:"title"`
	Description   string `json:"description"`
	Reviewers     []struct {
		ID string `json:"id"`
	} `json:"reviewers"`
}

// prUpdateInput omits unset fields, which Azure DevOps would otherwise blank.
type prUpdateInput struct {
	Title         string `json:"title,omitempty"`
	Description   string `json:"description,omitempty"`
	TargetRefName string `json:"targetRefName,omitempty"`
}

type prList struct {
	Value []*pr `json:"value"`
	Count int   `json:"count"`
}

type pr struct {
	Repository struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		URL     string `json:"url"`
		Project struct {
			ID          string `json:"id"`
			Name        string `json:"name"`
			Description string `json:"description"`
			URL         string `json:"url"`
			State       string `json:"state"`
			Revision    int    `json:"revision"`
		} `json:"project"`
		RemoteURL string `json:"remoteUrl"`
	} `json:"repository"`
	PullRequestID int    `json:"pullRequestId"`
	CodeReviewID  int    `json:"codeReviewId"`
	Status        string `json:"status"`
	CreatedBy     struct {
		ID          string `json:"id"`
		DisplayName string `json:"displayName"`
		UniqueName  string `json:"uniqueName"`
		URL         string `json:"url"`
		ImageURL    string `json:"imageUrl"`
	} `json:"createdBy"`
	CreationDate          time.Time   `json:"creationDate"`
	ClosedDate            null.String `json:"closedDate"`
	Title                 string      `json:"title"`
	Description           string      `json:"description"`
	SourceRefName         string      `json:"sourceRefName"`
	TargetRefName         string      `json:"targetRefName"`
	MergeStatus           string      `json:"mergeStatus"`
	IsDraft               bool        `json:"isDraft"`
	MergeID               string      `json:"mergeId"`
	LastMergeSourceCommit struct {
		CommitID string `json:"commitId"`
		URL      string `json:"url"`
	} `json:"lastMergeSourceCommit"`
	LastMergeTargetCommit struct {
		CommitID string `json:"commitId"`
		URL      string `json:"url"`
	} `json:"lastMergeTargetCommit"`
	Reviewers []struct {
		ReviewerURL string `json:"reviewerUrl"`
		Vote        int    `json:"vote"`
		ID          string `json:"id"`
		DisplayName string `json:"displayName"`
		UniqueName  string `json:"uniqueName"`
		URL         string `json:"url"`
		ImageURL    string `json:"imageUrl"`
	} `json:"reviewers"`
	URL   string `json:"url"`
	Links struct {
		Self struct {
			Href string `json:"href"`
		} `json:"self"`
		Repository struct {
			Href string `json:"href"`
		} `json:"repository"`
		WorkItems struct {
			Href string `json:"href"`
		} `json:"workItems"`
		SourceBranch struct {
			Href string `json:"href"`
		} `json:"sourceBranch"`
		TargetBranch struct {
			Href string `json:"href"`
		} `json:"targetBranch"`
		SourceCommit struct {
			Href string `json:"href"`
		} `json:"sourceCommit"`
		TargetCommit struct {
			Href string `json:"href"`
		} `json:"targetCommit"`
		CreatedBy struct {
			Href string `json:"href"`
		} `json:"createdBy"`
		Iterations struct {
			Href string `json:"href"`
		} `json:"iterations"`
	} `json:"_links"`
	SupportsIterations bool   `json:"supportsIterations"`
	ArtifactID         string `json:"artifactId"`
}

func encodePullRequestListOptions(opts scm.PullRequestListOptions) string {
	params := url.Values{}
	params.Set("api-version", "6.0")
	params.Set("searchCriteria.status", "active")
	if opts.Closed {
		params.Set("searchCriteria.status", "all")
	}
	params.Set("$top", strconv.Itoa(opts.Size))
	if opts.Page > 1 {
		params.Set("$skip", strconv.Itoa((opts.Page-1)*opts.Size))
	}
	return params.Encode()
}

func convertPullRequest(from *pr) *scm.PullRequest {
	return &scm.PullRequest{
		Number: from.PullRequestID,
		Title:  from.Title,
		Body:   from.Description,
		Sha:    from.LastMergeSourceCommit.CommitID,
		Source: scm.TrimRef(from.SourceRefName),
		Target: scm.TrimRef(from.TargetRefName),
		Link:   from.URL,
		Draft:  from.IsDraft,
		Closed: from.ClosedDate.Valid,
		Merged: from.Status == "completed",
		Ref:    fmt.Sprintf("refs/pull/%d/merge", from.PullRequestID),
		Head: scm.Reference{
			Name: scm.TrimRef(from.SourceRefName),
			Sha:  from.LastMergeSourceCommit.CommitID,
		},
		Base: scm.Reference{
			Name: scm.TrimRef(from.TargetRefName),
			Sha:  from.LastMergeTargetCommit.CommitID,
		},
		Author: scm.User{
			Login:  from.CreatedBy.UniqueName,
			Avatar: from.CreatedBy.ImageURL,
		},
		Created: from.CreationDate,
	}
}
