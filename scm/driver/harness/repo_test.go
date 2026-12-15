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
	"time"

	"github.com/drone/go-scm/scm"
	"github.com/drone/go-scm/scm/transport"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/h2non/gock"
)

func TestConvertRepositoryNamespace(t *testing.T) {
	tests := []struct {
		name string
		path string
		want string
	}{
		{name: "project scope", path: "account/org/project/repository", want: "account/org/project"},
		{name: "org scope", path: "account/org/repository", want: "account/org"},
		{name: "account scope", path: "account/repository", want: "account"},
		{name: "empty path", path: "", want: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := convertRepository(&repository{Path: tc.path})
			if got.Namespace != tc.want {
				t.Errorf("Want namespace %q, got %q", tc.want, got.Namespace)
			}
		})
	}
}

func TestConvertRepositoryMetadata(t *testing.T) {
	const updatedMillis = int64(1675389801066)
	got := convertRepository(&repository{
		Path:        "account/org/project/repository",
		Description: "Harness repository",
		Updated:     updatedMillis,
	})

	if got.Namespace != "account/org/project" {
		t.Errorf("Want namespace %q, got %q", "account/org/project", got.Namespace)
	}
	if got.Description != "Harness repository" {
		t.Errorf("Want description %q, got %q", "Harness repository", got.Description)
	}
	wantUpdated := time.UnixMilli(updatedMillis).UTC()
	if !got.Updated.Equal(wantUpdated) {
		t.Errorf("Want updated time %v, got %v", wantUpdated, got.Updated)
	}

	got = convertRepository(&repository{})
	if !got.Updated.IsZero() {
		t.Errorf("Want zero updated time, got %v", got.Updated)
	}
}

func TestRepositoryFind(t *testing.T) {
	if harnessPAT == "" {
		defer gock.Off()

		gock.New(gockOrigin).
			Get("/gateway/code/api/v1/repos/demo").
			MatchParam("accountIdentifier", "px7xd_BFRCi-pfWPYXVjvw").
			MatchParam("orgIdentifier", "default").
			MatchParam("projectIdentifier", "codeciintegration").
			MatchParam("routingId", "px7xd_BFRCi-pfWPYXVjvw").
			Reply(200).
			Type("application/json").
			File("testdata/repo.json")
	}
	client, _ := New(gockOrigin, harnessOrg, harnessAccount, harnessProject)
	client.Client = &http.Client{
		Transport: &transport.Custom{
			Before: func(r *http.Request) {
				r.Header.Set("x-api-key", harnessPAT)
			},
		},
	}
	got, _, err := client.Repositories.Find(context.Background(), "demo")
	if err != nil {
		t.Error(err)
		return
	}

	want := new(scm.Repository)
	raw, _ := ioutil.ReadFile("testdata/repo.json.golden")
	_ = json.Unmarshal(raw, want)

	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("Unexpected Results")
		t.Log(diff)
	}
}

func TestRepositoryList(t *testing.T) {
	if harnessPAT == "" {
		defer gock.Off()

		gock.New(gockOrigin).
			Get("/gateway/code/api/v1/repos").
			MatchParam("page", "1").
			MatchParam("limit", "20").
			MatchParam("sort", "path").
			MatchParam("order", "asc").
			MatchParam("accountIdentifier", "px7xd_BFRCi-pfWPYXVjvw").
			MatchParam("orgIdentifier", "default").
			MatchParam("projectIdentifier", "codeciintegration").
			MatchParam("routingId", "px7xd_BFRCi-pfWPYXVjvw").
			Reply(200).
			Type("application/json").
			File("testdata/repos.json")
	}
	client, _ := New(gockOrigin, harnessOrg, harnessAccount, harnessProject)
	client.Client = &http.Client{
		Transport: &transport.Custom{
			Before: func(r *http.Request) {
				r.Header.Set("x-api-key", harnessPAT)
			},
		},
	}
	got, _, err := client.Repositories.List(context.Background(), scm.ListOptions{Page: 1, Size: 20})
	if err != nil {
		t.Error(err)
		return
	}

	want := []*scm.Repository{}
	raw, _ := ioutil.ReadFile("testdata/repos.json.golden")
	_ = json.Unmarshal(raw, &want)

	if harnessPAT != "" && len(got) > 0 {
		// pass when running against a live harness instance and we get more than one repo
		return
	}
	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("Unexpected Results")
		t.Log(diff)
	}
}

func TestRepositoryHookList(t *testing.T) {
	if harnessPAT == "" {
		defer gock.Off()

		gock.New(gockOrigin).
			Get("/gateway/code/api/v1/repos/thomas/webhooks").
			MatchParam("accountIdentifier", "px7xd_BFRCi-pfWPYXVjvw").
			MatchParam("orgIdentifier", "default").
			MatchParam("projectIdentifier", "codeciintegration").
			MatchParam("routingId", "px7xd_BFRCi-pfWPYXVjvw").
			MatchParam("page", "1").
			MatchParam("limit", "30").
			MatchParam("sort", "display_name").
			MatchParam("order", "asc").
			Reply(200).
			Type("application/json").
			File("testdata/hooks.json")
	}
	client, _ := New(gockOrigin, harnessOrg, harnessAccount, harnessProject)
	client.Client = &http.Client{
		Transport: &transport.Custom{
			Before: func(r *http.Request) {
				r.Header.Set("x-api-key", harnessPAT)
			},
		},
	}
	got, _, err := client.Repositories.ListHooks(context.Background(), harnessRepo, scm.ListOptions{Page: 1, Size: 30})
	if err != nil {
		t.Error(err)
		return
	}

	want := []*scm.Hook{}
	raw, _ := ioutil.ReadFile("testdata/hooks.json.golden")
	_ = json.Unmarshal(raw, &want)

	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("Unexpected Results")
		t.Log(diff)
	}
}

func TestRepositoryFindHook(t *testing.T) {
	if harnessPAT == "" {
		defer gock.Off()

		gock.New(gockOrigin).
			Get("/gateway/code/api/v1/repos/thomas/webhooks/6").
			MatchParam("accountIdentifier", "px7xd_BFRCi-pfWPYXVjvw").
			MatchParam("orgIdentifier", "default").
			MatchParam("projectIdentifier", "codeciintegration").
			MatchParam("routingId", "px7xd_BFRCi-pfWPYXVjvw").
			Reply(200).
			Type("application/json").
			File("testdata/hook.json")
	}
	client, _ := New(gockOrigin, harnessOrg, harnessAccount, harnessProject)
	client.Client = &http.Client{
		Transport: &transport.Custom{
			Before: func(r *http.Request) {
				r.Header.Set("x-api-key", harnessPAT)
			},
		},
	}
	got, _, err := client.Repositories.FindHook(context.Background(), harnessRepo, "6")
	if err != nil {
		t.Error(err)
		return
	}

	want := new(scm.Hook)
	raw, _ := ioutil.ReadFile("testdata/hook.json.golden")
	_ = json.Unmarshal(raw, &want)

	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("Unexpected Results")
		t.Log(diff)
	}
}

func TestRepositoryCreateStatus(t *testing.T) {
	if harnessPAT == "" {
		defer gock.Off()

		gock.New(gockOrigin).
			Put("/gateway/code/api/v1/repos/thomas/checks/commits/abc123").
			MatchParam("accountIdentifier", "px7xd_BFRCi-pfWPYXVjvw").
			MatchParam("orgIdentifier", "default").
			MatchParam("projectIdentifier", "codeciintegration").
			MatchParam("routingId", "px7xd_BFRCi-pfWPYXVjvw").
			Reply(200).
			Type("application/json").
			File("testdata/status.json")
	}
	client, _ := New(gockOrigin, harnessOrg, harnessAccount, harnessProject)
	client.Client = &http.Client{
		Transport: &transport.Custom{
			Before: func(r *http.Request) {
				r.Header.Set("x-api-key", harnessPAT)
			},
		},
	}
	in := &scm.StatusInput{
		State:  scm.StateSuccess,
		Label:  "aiCodeReview",
		Desc:   "All checks passed",
		Target: "https://qa.harness.io/pr/1",
	}
	got, _, err := client.Repositories.CreateStatus(context.Background(), harnessRepo, "abc123", in)
	if err != nil {
		t.Error(err)
		return
	}

	want := new(scm.Status)
	raw, _ := ioutil.ReadFile("testdata/status.json.golden")
	_ = json.Unmarshal(raw, want)

	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("Unexpected Results")
		t.Log(diff)
	}
}

func TestRepositoryHookCreateDelete(t *testing.T) {
	if harnessPAT == "" {
		defer gock.Off()

		gock.New(gockOrigin).
			Post("/gateway/code/api/v1/repos/thomas/webhooks").
			MatchParam("accountIdentifier", "px7xd_BFRCi-pfWPYXVjvw").
			MatchParam("orgIdentifier", "default").
			MatchParam("projectIdentifier", "codeciintegration").
			MatchParam("routingId", "px7xd_BFRCi-pfWPYXVjvw").
			Reply(200).
			Type("application/json").
			File("testdata/hook_create.json")
	}
	client, _ := New(gockOrigin, harnessOrg, harnessAccount, harnessProject)
	client.Client = &http.Client{
		Transport: &transport.Custom{
			Before: func(r *http.Request) {
				r.Header.Set("x-api-key", harnessPAT)
			},
		},
	}
	in := &scm.HookInput{
		Name:       "drone",
		Target:     "https://example.com",
		Secret:     "topsecret",
		SkipVerify: true,
	}
	got, _, err := client.Repositories.CreateHook(context.Background(), harnessRepo, in)
	if err != nil {
		t.Error(err)
		return
	}

	want := new(scm.Hook)
	raw, _ := ioutil.ReadFile("testdata/hook_create.json.golden")
	_ = json.Unmarshal(raw, want)

	if diff := cmp.Diff(got, want, cmpopts.IgnoreFields(scm.Hook{}, "ID")); diff != "" {
		t.Errorf("Unexpected Results")
		t.Log(diff)
	}
	// delete webhook
	if harnessPAT == "" {
		defer gock.Off()

		gock.New(gockOrigin).
			Delete(fmt.Sprintf("/gateway/code/api/v1/repos/thomas/webhooks/%s", got.ID)).
			MatchParam("accountIdentifier", "px7xd_BFRCi-pfWPYXVjvw").
			MatchParam("orgIdentifier", "default").
			MatchParam("projectIdentifier", "codeciintegration").
			MatchParam("routingId", "px7xd_BFRCi-pfWPYXVjvw").
			Reply(204)
	}
	client, _ = New(gockOrigin, harnessOrg, harnessAccount, harnessProject)
	client.Client = &http.Client{
		Transport: &transport.Custom{
			Before: func(r *http.Request) {
				r.Header.Set("x-api-key", harnessPAT)
			},
		},
	}

	_, deleteErr := client.Repositories.DeleteHook(context.Background(), harnessRepo, got.ID)
	if deleteErr != nil {
		t.Error(deleteErr)
		return
	}
}
