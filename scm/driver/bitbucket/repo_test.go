// Copyright 2017 Drone.IO Inc. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package bitbucket

import (
	"context"
	"encoding/json"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/drone/go-scm/scm"

	"github.com/google/go-cmp/cmp"
	"github.com/h2non/gock"
)

func TestRepositoryFind(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.bitbucket.org").
		Get("/2.0/repositories/atlassian/stash-example-plugin").
		Reply(200).
		Type("application/json").
		File("testdata/repo.json")

	client, _ := New("https://api.bitbucket.org")
	got, _, err := client.Repositories.Find(context.Background(), "atlassian/stash-example-plugin")
	if err != nil {
		t.Error(err)
	}

	want := new(scm.Repository)
	raw, _ := ioutil.ReadFile("testdata/repo.json.golden")
	json.Unmarshal(raw, &want)

	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("Unexpected Results")
		t.Log(diff)
	}
}

func TestRepositoryFind_NotFound(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.bitbucket.org").
		Get("/2.0/repositories/dev/null").
		Reply(404).
		Type("application/json").
		File("testdata/error.json")

	client, _ := New("https://api.bitbucket.org")
	_, _, err := client.Repositories.Find(context.Background(), "dev/null")
	if err == nil {
		t.Errorf("Expect not found message")
	}

	if got, want := err.Error(), "Repository dev/null not found"; got != want {
		t.Errorf("Want error message %q, got %q", want, got)
	}
}

func TestRepositoryPerms_Admin(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.bitbucket.org").
		Get("/2.0/user/workspaces/atlassian/permissions/repositories").
		MatchParam("pagelen", "1").
		Reply(200).
		Type("application/json").
		File("testdata/user_repo_perm_admin.json")

	client, _ := New("https://api.bitbucket.org")
	got, _, err := client.Repositories.FindPerms(context.Background(), "atlassian/stash-example-plugin")
	if err != nil {
		t.Fatal(err)
	}

	want := &scm.Perm{Pull: true, Push: true, Admin: true}
	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("Unexpected Results")
		t.Log(diff)
	}
}

func TestRepositoryPerms_Write(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.bitbucket.org").
		Get("/2.0/user/workspaces/atlassian/permissions/repositories").
		MatchParam("pagelen", "1").
		Reply(200).
		Type("application/json").
		File("testdata/user_repo_perm_write.json")

	client, _ := New("https://api.bitbucket.org")
	got, _, err := client.Repositories.FindPerms(context.Background(), "atlassian/stash-example-plugin")
	if err != nil {
		t.Fatal(err)
	}

	want := &scm.Perm{Pull: true, Push: true, Admin: false}
	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("Unexpected Results")
		t.Log(diff)
	}
}

func TestRepositoryPerms_Read(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.bitbucket.org").
		Get("/2.0/user/workspaces/atlassian/permissions/repositories").
		MatchParam("pagelen", "1").
		Reply(200).
		Type("application/json").
		File("testdata/user_repo_perm_read.json")

	client, _ := New("https://api.bitbucket.org")
	got, _, err := client.Repositories.FindPerms(context.Background(), "atlassian/stash-example-plugin")
	if err != nil {
		t.Fatal(err)
	}

	want := &scm.Perm{Pull: true, Push: false, Admin: false}
	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("Unexpected Results")
		t.Log(diff)
	}
}

func TestRepositoryPerms_NoAccess(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.bitbucket.org").
		Get("/2.0/user/workspaces/atlassian/permissions/repositories").
		MatchParam("pagelen", "1").
		Reply(200).
		Type("application/json").
		File("testdata/user_repo_perm_empty.json")

	client, _ := New("https://api.bitbucket.org")
	_, _, err := client.Repositories.FindPerms(context.Background(), "atlassian/stash-example-plugin")
	if err == nil {
		t.Fatal("Expected error when user has no access")
	}
}

func TestRepositoryPermsWithWorkspaceInURL(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.bitbucket.org").
		Get("/2.0/user/workspaces/my-workspace/permissions/repositories").
		MatchParam("pagelen", "1").
		Reply(200).
		Type("application/json").
		File("testdata/user_repo_perm_admin.json")

	client, _ := New("https://api.bitbucket.org/repositories/my-workspace")
	got, _, err := client.Repositories.FindPerms(context.Background(), "my-repo")
	if err != nil {
		t.Fatal(err)
	}

	want := &scm.Perm{Pull: true, Push: true, Admin: true}
	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("Unexpected Results")
		t.Log(diff)
	}
}

func TestRepositoryPermsWithWorkspaceInURLAndFullRepoName(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.bitbucket.org").
		Get("/2.0/user/workspaces/my-workspace/permissions/repositories").
		MatchParam("pagelen", "1").
		Reply(200).
		Type("application/json").
		File("testdata/user_repo_perm_admin.json")

	client, _ := New("https://api.bitbucket.org/repositories/my-workspace")
	got, _, err := client.Repositories.FindPerms(context.Background(), "my-workspace/my-repo")
	if err != nil {
		t.Fatal(err)
	}

	want := &scm.Perm{Pull: true, Push: true, Admin: true}
	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("Unexpected Results")
		t.Log(diff)
	}
}

func TestRepositoryPermsIterateWorkspaces(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.bitbucket.org").
		Get("/2.0/user/workspaces").
		MatchParam("page", "1").
		MatchParam("pagelen", "100").
		Reply(200).
		Type("application/json").
		File("testdata/user_workspaces.json")

	// my-workspace: no access
	gock.New("https://api.bitbucket.org").
		Get("/2.0/user/workspaces/my-workspace/permissions/repositories").
		MatchParam("pagelen", "1").
		Reply(200).
		Type("application/json").
		File("testdata/user_repo_perm_empty.json")

	// team-workspace: admin
	gock.New("https://api.bitbucket.org").
		Get("/2.0/user/workspaces/team-workspace/permissions/repositories").
		MatchParam("pagelen", "1").
		Reply(200).
		Type("application/json").
		File("testdata/user_repo_perm_admin.json")

	client, _ := New("https://api.bitbucket.org")
	got, _, err := client.Repositories.FindPerms(context.Background(), "test-repo")
	if err != nil {
		t.Fatal(err)
	}

	want := &scm.Perm{Pull: true, Push: true, Admin: true}
	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("Unexpected Results")
		t.Log(diff)
	}
}

func TestRepositoryList(t *testing.T) {
	defer gock.Off()

	// Workspace list (sorted)
	gock.New("https://api.bitbucket.org").
		Get("/2.0/user/workspaces").
		Reply(200).
		Type("application/json").
		BodyString(`{"values": [{"workspace": {"slug": "atlassian"}}], "next": ""}`)

	// Count query (pagelen=1 to read "size" field)
	gock.New("https://api.bitbucket.org").
		Get("/2.0/repositories/atlassian").
		MatchParam("pagelen", "1").
		Reply(200).
		Type("application/json").
		BodyString(`{"values": [{}], "size": 1, "next": ""}`)

	// Actual data fetch
	gock.New("https://api.bitbucket.org").
		Get("/2.0/repositories/atlassian").
		Reply(200).
		Type("application/json").
		File("testdata/repos-2.json")

	opts := scm.ListOptions{Size: 1}
	client, _ := New("https://api.bitbucket.org")

	got, _, err := client.Repositories.List(context.Background(), opts)
	if err != nil {
		t.Error(err)
	}

	if len(got) != 1 {
		t.Errorf("Expected 1 repository, got %d", len(got))
	}

	if len(got) > 0 {
		if got[0].Namespace != "atlassian" {
			t.Errorf("Expected namespace 'atlassian', got '%s'", got[0].Namespace)
		}
		if got[0].Name != "stash-example-plugin" {
			t.Errorf("Expected name 'stash-example-plugin', got '%s'", got[0].Name)
		}
	}
}

func TestRepositoryListV2(t *testing.T) {
	defer gock.Off()

	// Workspace list (sorted)
	gock.New("https://api.bitbucket.org").
		Get("/2.0/user/workspaces").
		Reply(200).
		Type("application/json").
		BodyString(`{"values": [{"workspace": {"slug": "atlassian"}}], "next": ""}`)

	// Count query (pagelen=1 to read "size" field)
	gock.New("https://api.bitbucket.org").
		Get("/2.0/repositories/atlassian").
		MatchParam("pagelen", "1").
		Reply(200).
		Type("application/json").
		BodyString(`{"values": [{}], "size": 1, "next": ""}`)

	// Actual data fetch with search filter
	gock.New("https://api.bitbucket.org").
		Get("/2.0/repositories/atlassian").
		MatchParam("q", "name~\\\"plugin1\\\"").
		MatchParam("role", "member").
		Reply(200).
		Type("application/json").
		File("testdata/repos_filter.json")

	got := []*scm.Repository{}
	opts := scm.RepoListOptions{RepoSearchTerm: scm.RepoSearchTerm{RepoName: "plugin1"}}
	client, _ := New("https://api.bitbucket.org")

	repos, _, err := client.Repositories.ListV2(context.Background(), opts)
	if err != nil {
		t.Error(err)
	}
	got = append(got, repos...)

	want := []*scm.Repository{}
	raw, _ := ioutil.ReadFile("testdata/repos_filter.json.golden")
	json.Unmarshal(raw, &want)

	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("Unexpected Results")
		t.Log(diff)
	}
}

func TestRepositoryListNamespace(t *testing.T) {
	var gotPath string
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		raw, err := ioutil.ReadFile("testdata/repos_filter.json")
		if err != nil {
			t.Errorf("failed reading fixture: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_, _ = w.Write(raw)
	}))
	defer srv.Close()

	client, err := New(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	got, _, err := client.Repositories.ListNamespace(context.Background(), "atlassian", scm.ListOptions{Page: 1, Size: 30})
	if err != nil {
		t.Fatal(err)
	}

	if gotPath != "/2.0/repositories/atlassian" {
		t.Errorf("Want path %q, got %q", "/2.0/repositories/atlassian", gotPath)
	}
	if gotQuery != "page=1&pagelen=30" {
		t.Errorf("Want query %q without role=member, got %q", "page=1&pagelen=30", gotQuery)
	}

	want := []*scm.Repository{}
	raw, _ := ioutil.ReadFile("testdata/repos_filter.json.golden")
	json.Unmarshal(raw, &want)

	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("Unexpected Results")
		t.Log(diff)
	}
}

func TestRepositoryListWithPartialWorkspaceFailure(t *testing.T) {
	defer gock.Off()

	// Workspace list (sorted)
	gock.New("https://api.bitbucket.org").
		Get("/2.0/user/workspaces").
		Reply(200).
		Type("application/json").
		BodyString(`{"values": [{"workspace": {"slug": "workspace-1"}}, {"workspace": {"slug": "workspace-2"}}], "next": ""}`)

	// First workspace: count query fails with 403
	gock.New("https://api.bitbucket.org").
		Get("/2.0/repositories/workspace-1").
		MatchParam("pagelen", "1").
		Reply(403).
		Type("application/json").
		BodyString(`{"error": {"message": "Access denied"}}`)

	// Second workspace: count query succeeds
	gock.New("https://api.bitbucket.org").
		Get("/2.0/repositories/workspace-2").
		MatchParam("pagelen", "1").
		Reply(200).
		Type("application/json").
		BodyString(`{"values": [{}], "size": 1, "next": ""}`)

	// Second workspace: actual data fetch
	gock.New("https://api.bitbucket.org").
		Get("/2.0/repositories/workspace-2").
		Reply(200).
		Type("application/json").
		File("testdata/repos-2.json")

	opts := scm.ListOptions{Size: 1}
	client, _ := New("https://api.bitbucket.org")

	got, _, err := client.Repositories.List(context.Background(), opts)
	if err != nil {
		t.Error(err)
	}

	// Should still get repositories from workspace-2 even though workspace-1 failed
	if len(got) != 1 {
		t.Errorf("Expected 1 repository from accessible workspace, got %d", len(got))
	}

	if len(got) > 0 {
		if got[0].Namespace != "atlassian" {
			t.Errorf("Expected namespace 'atlassian', got '%s'", got[0].Namespace)
		}
		if got[0].Name != "stash-example-plugin" {
			t.Errorf("Expected name 'stash-example-plugin', got '%s'", got[0].Name)
		}
	}
}

func TestStatusList(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.bitbucket.org").
		Get("/2.0/repositories/atlassian/stash-example-plugin/commit/a6e5e7d797edf751cbd839d6bd4aef86c941eec9/statuses").
		MatchParam("page", "1").
		MatchParam("pagelen", "30").
		Reply(200).
		Type("application/json").
		File("testdata/statuses.json")

	client, _ := New("https://api.bitbucket.org")
	got, res, err := client.Repositories.ListStatus(context.Background(), "atlassian/stash-example-plugin", "a6e5e7d797edf751cbd839d6bd4aef86c941eec9", scm.ListOptions{Size: 30, Page: 1})
	if err != nil {
		t.Error(err)
		return
	}

	want := []*scm.Status{}
	raw, _ := ioutil.ReadFile("testdata/statuses.json.golden")
	json.Unmarshal(raw, &want)

	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("Unexpected Results")
		t.Log(diff)
	}

	t.Run("Page", testPage(res))
}

func TestStatusCreate(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.bitbucket.org").
		Post("/2.0/repositories/atlassian/stash-example-plugin/commit/a6e5e7d797edf751cbd839d6bd4aef86c941eec9/statuses/build").
		Reply(201).
		Type("application/json").
		File("testdata/status.json")

	in := &scm.StatusInput{
		Title:  "BUILD-22",
		Desc:   "Build has completed successfully",
		Label:  "continuous-integration/drone",
		State:  scm.StateSuccess,
		Target: "https://ci.example.com/1000/output",
	}

	client, _ := New("https://api.bitbucket.org")
	got, _, err := client.Repositories.CreateStatus(context.Background(), "atlassian/stash-example-plugin", "a6e5e7d797edf751cbd839d6bd4aef86c941eec9", in)
	if err != nil {
		t.Error(err)
		return
	}

	want := new(scm.Status)
	raw, _ := ioutil.ReadFile("testdata/status.json.golden")
	json.Unmarshal(raw, &want)

	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("Unexpected Results")
		t.Log(diff)
	}
}

func TestRepositoryHookFind(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.bitbucket.org").
		Get("/2.0/repositories/atlassian/stash-example-plugin/hooks/{d53603cc-3f67-45ea-b310-aaa5ef6ec061}").
		Reply(200).
		Type("application/json").
		File("testdata/hook.json")

	client, _ := New("https://api.bitbucket.org")
	got, _, err := client.Repositories.FindHook(context.Background(), "atlassian/stash-example-plugin", "{d53603cc-3f67-45ea-b310-aaa5ef6ec061}")
	if err != nil {
		t.Error(err)
		return
	}

	want := new(scm.Hook)
	raw, _ := ioutil.ReadFile("testdata/hook.json.golden")
	json.Unmarshal(raw, want)

	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("Unexpected Results")
		t.Log(diff)
	}
}

func TestRepositoryHookList(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.bitbucket.org").
		Get("/2.0/repositories/atlassian/stash-example-plugin/hooks").
		MatchParam("page", "1").
		MatchParam("pagelen", "30").
		Reply(200).
		Type("application/json").
		File("testdata/hooks.json")

	client, _ := New("https://api.bitbucket.org")
	got, _, err := client.Repositories.ListHooks(context.Background(), "atlassian/stash-example-plugin", scm.ListOptions{Size: 30, Page: 1})
	if err != nil {
		t.Error(err)
		return
	}

	want := []*scm.Hook{}
	raw, _ := ioutil.ReadFile("testdata/hooks.json.golden")
	json.Unmarshal(raw, &want)

	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("Unexpected Results")
		t.Log(diff)
	}
}

func TestRepositoryHookCreate(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.bitbucket.org").
		Post("/2.0/repositories/atlassian/stash-example-plugin/hooks").
		Reply(201).
		Type("application/json").
		File("testdata/hook.json")

	client, _ := New("https://api.bitbucket.org")
	got, _, err := client.Repositories.CreateHook(context.Background(), "atlassian/stash-example-plugin", &scm.HookInput{})
	if err != nil {
		t.Error(err)
		return
	}

	want := new(scm.Hook)
	raw, _ := ioutil.ReadFile("testdata/hook.json.golden")
	json.Unmarshal(raw, want)

	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("Unexpected Results")
		t.Log(diff)
	}
}

func TestRepositoryHookUpdate(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.bitbucket.org").
		Put("/2.0/repositories/atlassian/stash-example-plugin/hooks/{d53603cc-3f67-45ea-b310-aaa5ef6ec061}").
		Reply(200).
		Type("application/json").
		File("testdata/hook.json")

	client, _ := New("https://api.bitbucket.org")
	got, _, err := client.Repositories.UpdateHook(context.Background(), "atlassian/stash-example-plugin", "{d53603cc-3f67-45ea-b310-aaa5ef6ec061}", &scm.HookInput{})
	if err != nil {
		t.Error(err)
		return
	}

	want := new(scm.Hook)
	raw, _ := ioutil.ReadFile("testdata/hook.json.golden")
	json.Unmarshal(raw, want)

	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("Unexpected Results")
		t.Log(diff)
	}
}

func TestRepositoryHookDelete(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.bitbucket.org").
		Delete("/2.0/repositories/atlassian/stash-example-plugin/hooks/{d53603cc-3f67-45ea-b310-aaa5ef6ec061}").
		Reply(204).Done()

	client, _ := New("https://api.bitbucket.org")
	_, err := client.Repositories.DeleteHook(context.Background(), "atlassian/stash-example-plugin", "{d53603cc-3f67-45ea-b310-aaa5ef6ec061}")
	if err != nil {
		t.Error(err)
	}
}

func TestConvertFromState(t *testing.T) {
	tests := []struct {
		src scm.State
		dst string
	}{
		{
			src: scm.StateCanceled,
			dst: "FAILED",
		},
		{
			src: scm.StateError,
			dst: "FAILED",
		},
		{
			src: scm.StateFailure,
			dst: "FAILED",
		},
		{
			src: scm.StatePending,
			dst: "INPROGRESS",
		},
		{
			src: scm.StateRunning,
			dst: "INPROGRESS",
		},
		{
			src: scm.StateSuccess,
			dst: "SUCCESSFUL",
		},
		{
			src: scm.StateUnknown,
			dst: "FAILED",
		},
	}
	for _, test := range tests {
		if got, want := convertFromState(test.src), test.dst; got != want {
			t.Errorf("Want state %v converted to %s", test.src, test.dst)
		}
	}
}

func TestConvertState(t *testing.T) {
	tests := []struct {
		src string
		dst scm.State
	}{
		{
			src: "FAILED",
			dst: scm.StateFailure,
		},
		{
			src: "INPROGRESS",
			dst: scm.StatePending,
		},
		{
			src: "SUCCESSFUL",
			dst: scm.StateSuccess,
		},
		{
			src: "STOPPED",
			dst: scm.StateUnknown,
		},
	}
	for _, test := range tests {
		if got, want := convertState(test.src), test.dst; got != want {
			t.Errorf("Want state %s converted to %v", test.src, test.dst)
		}
	}
}

func TestConvertPerms(t *testing.T) {
	tests := []struct {
		src *perm
		dst *scm.Perm
	}{
		{
			src: &perm{Permissions: "admin"},
			dst: &scm.Perm{Admin: true, Push: true, Pull: true},
		},
		{
			src: &perm{Permissions: "write"},
			dst: &scm.Perm{Admin: false, Push: true, Pull: true},
		},
		{
			src: &perm{Permissions: "read"},
			dst: &scm.Perm{Admin: false, Push: false, Pull: true},
		},
		{
			src: nil,
			dst: &scm.Perm{Admin: false, Push: false, Pull: false},
		},
	}
	for _, test := range tests {
		src := new(perms)
		if test.src != nil {
			src.Values = append(src.Values, test.src)
		}
		dst := convertPerms(src)
		if diff := cmp.Diff(test.dst, dst); diff != "" {
			t.Errorf("Unexpected Results")
			t.Log(diff)
		}
	}
}
