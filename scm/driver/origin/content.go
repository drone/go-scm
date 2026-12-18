// Copyright 2026 Drone.IO Inc. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package origin

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/drone/go-scm/scm"
)

type contentService struct {
	client *wrapper
}

// Find returns the file at path, read at ref (the default branch when ref
// is empty). Origin rejects files larger than 1 MiB.
func (s *contentService) Find(ctx context.Context, repo, path, ref string) (*scm.Content, *scm.Response, error) {
	out := new(content)
	res, err := s.client.do(ctx, "GET", contentsPath(repo, path, ref), nil, out)
	if err != nil {
		return nil, res, err
	}
	if out.Type == "dir" {
		return nil, res, fmt.Errorf("origin: %q is a directory, not a file", path)
	}
	data, err := base64.StdEncoding.DecodeString(out.Content)
	if err != nil {
		return nil, res, fmt.Errorf("origin: decoding content of %q: %w", path, err)
	}
	var size int64
	if out.Size != "" {
		if size, err = out.Size.Int64(); err != nil {
			return nil, res, fmt.Errorf("origin: invalid size %q for %q: %w", out.Size, path, err)
		}
	}
	return &scm.Content{
		Path: out.Path,
		Data: data,
		// NB Origin returns the blob SHA for a file.
		BlobID:   out.Sha,
		Size:     size,
		Encoding: out.Encoding,
	}, res, nil
}

// Create writes a new file on an existing branch as a single commit.
func (s *contentService) Create(ctx context.Context, repo, path string, params *scm.ContentParams) (*scm.Response, error) {
	return s.commitFile(ctx, repo, path, params, false)
}

// Update replaces a file on an existing branch as a single commit. Origin
// has no separate create and update calls, so this is the same request as
// Create; the branch tip, not a blob SHA, guards against concurrent writes.
func (s *contentService) Update(ctx context.Context, repo, path string, params *scm.ContentParams) (*scm.Response, error) {
	return s.commitFile(ctx, repo, path, params, false)
}

// Delete removes a file on an existing branch as a single commit.
func (s *contentService) Delete(ctx context.Context, repo, path string, params *scm.ContentParams) (*scm.Response, error) {
	return s.commitFile(ctx, repo, path, params, true)
}

// List returns the immediate children of a directory. The endpoint is not
// paginated, so opts is ignored.
func (s *contentService) List(ctx context.Context, repo, path, ref string, _ scm.ListOptions) ([]*scm.ContentInfo, *scm.Response, error) {
	out := new(content)
	res, err := s.client.do(ctx, "GET", contentsPath(repo, path, ref), nil, out)
	if err != nil {
		return nil, res, err
	}
	return convertContentInfoList(out.Entries), res, nil
}

// commitFile writes one file change using Origin's create-commit-from-files
// endpoint. That endpoint needs the current branch tip as expectedHeadSha, so
// the write is two calls: read the branch ref, then post the commit. If the
// branch moves in between, Origin rejects the commit and the error is
// returned to the caller unchanged.
func (s *contentService) commitFile(ctx context.Context, repo, path string, params *scm.ContentParams, remove bool) (*scm.Response, error) {
	branch := strings.TrimPrefix(params.Branch, "refs/heads/")
	if branch == "" {
		return nil, errors.New("origin: a branch is required to write content")
	}
	if params.Signature.Name == "" || params.Signature.Email == "" {
		return nil, errors.New("origin: a commit author name and email are required to write content")
	}

	head := new(ref)
	refPath := fmt.Sprintf("repos/%s/git/ref/heads/%s", repo, escapePath(branch))
	if res, err := s.client.do(ctx, "GET", refPath, nil, head); err != nil {
		return res, err
	}

	file := &commitFileInput{Path: path}
	if remove {
		file.Delete = true
	} else {
		encoded := base64.StdEncoding.EncodeToString(params.Data)
		file.Content = &encoded
		file.Encoding = "base64"
	}
	in := &createCommitRequest{
		TargetBranch:    branch,
		ExpectedHeadSha: head.Object.Sha,
		Message:         params.Message,
		Author: commitIdentity{
			Name:  params.Signature.Name,
			Email: params.Signature.Email,
		},
		Files: []*commitFileInput{file},
	}
	commitPath := fmt.Sprintf("repos/%s/git/commits:createFromFiles", repo)
	return s.client.do(ctx, "POST", commitPath, in, nil)
}

// contentsPath builds the Get contents URL. Origin takes the file path as a
// query parameter rather than as part of the URL.
func contentsPath(repo, path, ref string) string {
	params := url.Values{}
	if path != "" {
		params.Set("path", path)
	}
	if ref != "" {
		params.Set("ref", ref)
	}
	endpoint := fmt.Sprintf("repos/%s/contents", repo)
	if query := params.Encode(); query != "" {
		endpoint = endpoint + "?" + query
	}
	return endpoint
}

type content struct {
	Type     string `json:"type"`
	Encoding string `json:"encoding"`
	// Size is a JSON string under Origin's 64-bit integer convention.
	// json.Number accepts both a quoted and a bare number.
	Size    json.Number `json:"size"`
	Name    string      `json:"name"`
	Path    string      `json:"path"`
	Sha     string      `json:"sha"`
	Content string      `json:"content"`
	Entries []*content  `json:"entries"`
}

type createCommitRequest struct {
	TargetBranch    string             `json:"targetBranch"`
	ExpectedHeadSha string             `json:"expectedHeadSha"`
	Message         string             `json:"message"`
	Author          commitIdentity     `json:"author"`
	Files           []*commitFileInput `json:"files"`
}

type commitIdentity struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// commitFileInput is a pointer-to-string for Content so that an empty file
// (content "") is still sent, while a delete omits the field.
type commitFileInput struct {
	Path     string  `json:"path"`
	Content  *string `json:"content,omitempty"`
	Encoding string  `json:"encoding,omitempty"`
	Delete   bool    `json:"delete,omitempty"`
}

func convertContentInfoList(from []*content) []*scm.ContentInfo {
	to := []*scm.ContentInfo{}
	for _, v := range from {
		to = append(to, convertContentInfo(v))
	}
	return to
}

func convertContentInfo(from *content) *scm.ContentInfo {
	to := &scm.ContentInfo{
		Path:   from.Path,
		BlobID: from.Sha,
	}
	switch from.Type {
	case "file":
		to.Kind = scm.ContentKindFile
	case "dir":
		to.Kind = scm.ContentKindDirectory
	default:
		to.Kind = scm.ContentKindUnsupported
	}
	return to
}
