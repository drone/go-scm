// Copyright 2017 Drone.IO Inc. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package harness

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/drone/go-scm/scm"
	"github.com/drone/go-scm/scm/transport"
	"github.com/google/go-cmp/cmp"
	"github.com/h2non/gock"
)

func TestPRFind(t *testing.T) {
	if harnessPAT == "" {
		defer gock.Off()

		gock.New(gockOrigin).
			Get("/gateway/code/api/v1/repos/thomas/pullreq/1").
			MatchParam("accountIdentifier", "px7xd_BFRCi-pfWPYXVjvw").
			MatchParam("orgIdentifier", "default").
			MatchParam("projectIdentifier", "codeciintegration").
			MatchParam("routingId", "px7xd_BFRCi-pfWPYXVjvw").
			Reply(200).
			Type("plain/text").
			File("testdata/pr.json")
	}
	client, _ := New(gockOrigin, harnessOrg, harnessAccount, harnessProject)
	client.Client = &http.Client{
		Transport: &transport.Custom{
			Before: func(r *http.Request) {
				r.Header.Set("x-api-key", harnessPAT)
			},
		},
	}
	got, _, err := client.PullRequests.Find(context.Background(), harnessRepo, 1)
	if err != nil {
		t.Error(err)
	}

	want := new(scm.PullRequest)
	raw, err := ioutil.ReadFile("testdata/pr.json.golden")
	if err != nil {
		t.Error(err)
	}
	err = json.Unmarshal(raw, want)
	if err != nil {
		t.Error(err)
	}

	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("Unexpected Results")
		t.Log(diff)
	}
}

func TestPRCommits(t *testing.T) {
	if harnessPAT == "" {
		defer gock.Off()

		gock.New(gockOrigin).
			Get("/gateway/code/api/v1/repos/thomas/pullreq/1/commits").
			MatchParam("accountIdentifier", "px7xd_BFRCi-pfWPYXVjvw").
			MatchParam("orgIdentifier", "default").
			MatchParam("projectIdentifier", "codeciintegration").
			MatchParam("routingId", "px7xd_BFRCi-pfWPYXVjvw").
			Reply(200).
			Type("plain/text").
			File("testdata/pr_commits.json")
	}
	client, _ := New(gockOrigin, harnessOrg, harnessAccount, harnessProject)
	client.Client = &http.Client{
		Transport: &transport.Custom{
			Before: func(r *http.Request) {
				r.Header.Set("x-api-key", harnessPAT)
			},
		},
	}
	got, _, err := client.PullRequests.ListCommits(context.Background(), harnessRepo, 1, scm.ListOptions{})
	if err != nil {
		t.Error(err)
	}

	want := []*scm.Commit{}
	raw, err := ioutil.ReadFile("testdata/pr_commits.json.golden")
	if err != nil {
		t.Error(err)
	}
	err = json.Unmarshal(raw, &want)
	if err != nil {
		t.Error(err)
	}

	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("Unexpected Results")
		t.Log(diff)
	}
}

func TestPullCreate(t *testing.T) {
	defer gock.Off()
	gock.New(gockOrigin).
		Post("/gateway/code/api/v1/repos/thomas/pullreq").
		MatchParam("accountIdentifier", "px7xd_BFRCi-pfWPYXVjvw").
		MatchParam("orgIdentifier", "default").
		MatchParam("projectIdentifier", "codeciintegration").
		MatchParam("routingId", "px7xd_BFRCi-pfWPYXVjvw").
		Reply(200).
		Type("plain/text").
		File("testdata/pr.json")

	client, _ := New(gockOrigin, harnessOrg, harnessAccount, harnessProject)
	client.Client = &http.Client{
		Transport: &transport.Custom{
			Before: func(r *http.Request) {
				r.Header.Set("x-api-key", harnessPAT)
			},
		},
	}

	input := scm.PullRequestInput{
		Title:  "pull title",
		Body:   "pull description",
		Source: "bla",
		Target: "main",
	}

	got, _, err := client.PullRequests.Create(context.Background(), harnessRepo, &input)
	if err != nil {
		t.Error(err)
		return
	}

	want := new(scm.PullRequest)
	raw, _ := ioutil.ReadFile("testdata/pr.json.golden")
	_ = json.Unmarshal(raw, want)

	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("Unexpected Results")
		t.Log(diff)
	}
}

func TestPRUpdate(t *testing.T) {
	defer gock.Off()
	gock.New(gockOrigin).
		Put("/gateway/code/api/v1/repos/thomas/pullreq/1").
		MatchParam("accountIdentifier", "px7xd_BFRCi-pfWPYXVjvw").
		MatchParam("orgIdentifier", "default").
		MatchParam("projectIdentifier", "codeciintegration").
		Reply(200).
		Type("application/json").
		File("testdata/pr.json")

	client, _ := New(gockOrigin, harnessOrg, harnessAccount, harnessProject)
	client.Client = &http.Client{
		Transport: &transport.Custom{
			Before: func(r *http.Request) {
				r.Header.Set("x-api-key", harnessPAT)
			},
		},
	}

	input := scm.PullRequestInput{
		Title:  "pull title",
		Body:   "pull description",
		Target: "main",
	}

	got, _, err := client.PullRequests.Update(context.Background(), harnessRepo, 1, &input)
	if err != nil {
		t.Error(err)
		return
	}

	want := new(scm.PullRequest)
	raw, _ := ioutil.ReadFile("testdata/pr.json.golden")
	_ = json.Unmarshal(raw, want)

	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("Unexpected Results")
		t.Log(diff)
	}
}

func TestPullGetPRFileDiff(t *testing.T) {
	defer gock.Off()
	gock.New(gockOrigin).
		Post("/gateway/code/api/v1/repos/thomas/pullreq/1/diff").
		MatchParam("accountIdentifier", "px7xd_BFRCi-pfWPYXVjvw").
		MatchParam("orgIdentifier", "default").
		MatchParam("projectIdentifier", "codeciintegration").
		MatchParam("path", "hello.go").
		Reply(200).
		Type("application/json").
		File("testdata/pr_file_diff.json")

	client, _ := New(gockOrigin, harnessOrg, harnessAccount, harnessProject)
	client.Client = &http.Client{
		Transport: &transport.Custom{
			Before: func(r *http.Request) {
				r.Header.Set("x-api-key", harnessPAT)
			},
		},
	}

	got, _, err := client.PullRequests.GetPRFileDiff(context.Background(), harnessRepo, 1, "hello.go")
	if err != nil {
		t.Error(err)
		return
	}
	if got == nil {
		t.Fatal("Expected a change for hello.go, got nil")
	}
	if got.Path != "hello.go" {
		t.Errorf("Unexpected path: %s", got.Path)
	}
	if got.Patch == "" {
		t.Error("Expected non-empty patch")
	}
}

func TestPRComment(t *testing.T) {
	defer gock.Off()
	gock.New(gockOrigin).
		Post(fmt.Sprintf("/gateway/code/api/v1/repos/%s/pullreq/1/comments", harnessRepo)).
		MatchParam("accountIdentifier", harnessAccount).
		MatchParam("orgIdentifier", harnessOrg).
		MatchParam("projectIdentifier", harnessProject).
		Reply(201).
		Type("plain/text").
		File("testdata/comment.json")

	client, _ := New(gockOrigin, harnessAccount, harnessOrg, harnessProject)
	client.Client = &http.Client{
		Transport: &transport.Custom{
			Before: func(r *http.Request) {
				r.Header.Set("x-api-key", harnessPAT)
			},
		},
	}

	input := scm.CommentInput{
		Body: "Comment to be created in the PR",
	}

	got, _, err := client.PullRequests.CreateComment(context.Background(), harnessRepo, 1, &input)
	if err != nil {
		t.Error(err)
		return
	}

	want := new(scm.Comment)
	raw, _ := ioutil.ReadFile("testdata/comment.json.golden")
	_ = json.Unmarshal(raw, want)

	if diff := cmp.Diff(got, want,
		cmpopts.IgnoreFields(scm.Comment{}, "Created", "Updated"),
		cmpopts.IgnoreFields(scm.User{}, "Created", "Updated")); diff != "" {
		t.Errorf("Unexpected Results")
		t.Log(diff)
	}
}

func TestPRAddReaction(t *testing.T) {
	defer gock.Off()
	gock.New(gockOrigin).
		Post(fmt.Sprintf("/gateway/code/api/v1/repos/%s/pullreq/1/comments/123/reactions/heart", harnessRepo)).
		MatchParam("accountIdentifier", harnessAccount).
		MatchParam("orgIdentifier", harnessOrg).
		MatchParam("projectIdentifier", harnessProject).
		Reply(200).
		Type("application/json").
		File("testdata/reaction.json")

	client, _ := New(gockOrigin, harnessAccount, harnessOrg, harnessProject)
	client.Client = &http.Client{
		Transport: &transport.Custom{
			Before: func(r *http.Request) {
				r.Header.Set("x-api-key", harnessPAT)
			},
		},
	}

	input := &scm.ReactionInput{
		Content: "heart",
	}

	got, _, err := client.PullRequests.AddReaction(context.Background(), harnessRepo, 1, 123, input)
	if err != nil {
		t.Error(err)
		return
	}

	want := new(scm.Reaction)
	raw, _ := ioutil.ReadFile("testdata/reaction.json.golden")
	_ = json.Unmarshal(raw, want)

	if diff := cmp.Diff(got, want,
		cmpopts.IgnoreFields(scm.User{}, "Created", "Updated")); diff != "" {
		t.Errorf("Unexpected Results")
		t.Log(diff)
	}
}

func TestPRDeleteReaction(t *testing.T) {
	defer gock.Off()
	gock.New(gockOrigin).
		Delete(fmt.Sprintf("/gateway/code/api/v1/repos/%s/pullreq/1/comments/123/reactions/heart", harnessRepo)).
		MatchParam("accountIdentifier", harnessAccount).
		MatchParam("orgIdentifier", harnessOrg).
		MatchParam("projectIdentifier", harnessProject).
		Reply(204)

	client, _ := New(gockOrigin, harnessAccount, harnessOrg, harnessProject)
	client.Client = &http.Client{
		Transport: &transport.Custom{
			Before: func(r *http.Request) {
				r.Header.Set("x-api-key", harnessPAT)
			},
		},
	}

	_, err := client.PullRequests.DeleteReaction(context.Background(), harnessRepo, 1, 123, "heart")
	if err != nil {
		t.Error(err)
	}
}

func TestPREditComment(t *testing.T) {
	defer gock.Off()
	gock.New(gockOrigin).
		Patch(fmt.Sprintf("/gateway/code/api/v1/repos/%s/pullreq/1/comments/1", harnessRepo)).
		MatchParam("accountIdentifier", harnessAccount).
		MatchParam("orgIdentifier", harnessOrg).
		MatchParam("projectIdentifier", harnessProject).
		Reply(200).
		Type("plain/text").
		File("testdata/comment.json")

	client, _ := New(gockOrigin, harnessAccount, harnessOrg, harnessProject)
	client.Client = &http.Client{
		Transport: &transport.Custom{
			Before: func(r *http.Request) {
				r.Header.Set("x-api-key", harnessPAT)
			},
		},
	}

	input := scm.CommentInput{
		Body: "Comment to be edited in the PR",
	}

	got, _, err := client.PullRequests.EditComment(context.Background(), harnessRepo, 1, 1, &input)
	if err != nil {
		t.Error(err)
		return
	}

	want := new(scm.Comment)
	raw, _ := ioutil.ReadFile("testdata/comment.json.golden")
	_ = json.Unmarshal(raw, want)

	if diff := cmp.Diff(got, want,
		cmpopts.IgnoreFields(scm.Comment{}, "Created", "Updated"),
		cmpopts.IgnoreFields(scm.User{}, "Created", "Updated")); diff != "" {
		t.Errorf("Unexpected Results")
		t.Log(diff)
	}
}
