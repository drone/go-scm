// Copyright 2026 Drone.IO Inc. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package origin implements a Cursor / Grok Build Origin client.
package origin

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/url"
	"strconv"
	"strings"

	"github.com/drone/go-scm/scm"
)

const defaultBaseURL = "https://api.cursor.com/v1/origin"

// New returns a new Origin API client.
func New(uri string) (*scm.Client, error) {
	base, err := url.Parse(uri)
	if err != nil {
		return nil, err
	}
	if !strings.HasSuffix(base.Path, "/") {
		base.Path = base.Path + "/"
	}

	client := &wrapper{new(scm.Client)}
	client.BaseURL = base
	// initialize services
	client.Driver = scm.DriverOrigin
	client.Linker = &linker{websiteAddress(base)}
	client.Contents = &contentService{client}
	client.Git = &gitService{client}
	client.Issues = &issueService{client}
	client.Milestones = &milestoneService{client}
	client.Organizations = &organizationService{client}
	client.PullRequests = &pullService{client}
	client.Repositories = &repositoryService{client}
	client.Releases = &releaseService{client}
	client.Reviews = &reviewService{client}
	client.Users = &userService{client}
	client.Webhooks = &webhookService{client: client}
	return client.Client, nil
}

// NewDefault returns a new Origin API client using the
// default api.cursor.com/v1/origin address.
func NewDefault() *scm.Client {
	client, _ := New(defaultBaseURL)
	return client
}

// wrapper wraps the Client to provide high level helper functions
// for making HTTP requests and unmarshaling the response.
type wrapper struct {
	*scm.Client
}

// do wraps the Client.Do function by creating the Request and
// unmarshaling the response.
func (c *wrapper) do(ctx context.Context, method, path string, in, out interface{}) (*scm.Response, error) {
	req := &scm.Request{
		Method: method,
		Path:   path,
	}
	if in != nil {
		buf := new(bytes.Buffer)
		if err := json.NewEncoder(buf).Encode(in); err != nil {
			return nil, err
		}
		req.Header = map[string][]string{
			"Content-Type": {"application/json"},
		}
		req.Body = buf
	}

	res, err := c.Client.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	res.ID = res.Header.Get("X-Request-ID")

	res.Rate.Limit, _ = strconv.Atoi(res.Header.Get("X-RateLimit-Limit"))
	res.Rate.Remaining, _ = strconv.Atoi(res.Header.Get("X-RateLimit-Remaining"))
	res.Rate.Reset, _ = strconv.ParseInt(res.Header.Get("X-RateLimit-Reset"), 10, 64)
	c.Client.SetRate(res.Rate)

	if res.Status > 300 {
		apiErr := new(Error)
		_ = json.NewDecoder(res.Body).Decode(apiErr)
		if apiErr.Message == "" {
			apiErr.Message = httpStatusText(res.Status)
		}
		return res, apiErr
	}

	if out == nil {
		return res, nil
	}

	if w, ok := out.(io.Writer); ok {
		_, err = io.Copy(w, res.Body)
		return res, err
	}

	return res, json.NewDecoder(res.Body).Decode(out)
}

func httpStatusText(status int) string {
	return "origin: HTTP " + strconv.Itoa(status)
}

// Error represents a Google RPC-style Origin API error.
type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string {
	return e.Message
}

// websiteAddress converts the Origin API URL to the web UI base URL.
func websiteAddress(u *url.URL) string {
	host, proto := u.Host, u.Scheme
	if host == "api.cursor.com" {
		return "https://cursor.com/codebase/"
	}
	return proto + "://" + host + "/codebase/"
}
