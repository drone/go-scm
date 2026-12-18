// Copyright 2026 Drone.IO Inc. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package origin

import (
	"context"
	"net/url"
	"testing"

	"github.com/drone/go-scm/scm"
	"github.com/h2non/gock"
)

var mockHeaders = map[string]string{
	"X-Request-ID":          "req_01JABCDEF",
	"X-RateLimit-Limit":     "3000",
	"X-RateLimit-Remaining": "2999",
	"X-RateLimit-Reset":     "1782929100",
}

func TestClient(t *testing.T) {
	client, err := New("https://api.cursor.com/v1/origin")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := client.BaseURL.String(), "https://api.cursor.com/v1/origin/"; got != want {
		t.Errorf("Want Client URL %q, got %q", want, got)
	}
	if got, want := client.Driver, scm.DriverOrigin; got != want {
		t.Errorf("Want Driver %v, got %v", want, got)
	}
}

func TestClient_Default(t *testing.T) {
	client := NewDefault()
	if got, want := client.BaseURL.String(), "https://api.cursor.com/v1/origin/"; got != want {
		t.Errorf("Want Client URL %q, got %q", want, got)
	}
}

func TestClient_Error(t *testing.T) {
	_, err := New("http://a b.com/")
	if err == nil {
		t.Errorf("Expect error when invalid URL")
	}
}

func TestWrapper_Do_RateAndError(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/repos/acme/rocket").
		Reply(404).
		SetHeaders(mockHeaders).
		JSON(map[string]interface{}{
			"code":    5,
			"message": "resource not found",
		})

	client := NewDefault()
	w := &wrapper{client}

	res, err := w.do(context.Background(), "GET", "repos/acme/rocket", nil, nil)
	if err == nil {
		t.Fatal("Expected API error, got nil")
	}
	if got, want := err.Error(), "resource not found"; got != want {
		t.Errorf("Want error message %q, got %q", want, got)
	}
	if got, want := res.ID, "req_01JABCDEF"; got != want {
		t.Errorf("Want X-Request-ID %q, got %q", want, got)
	}
	if got, want := res.Rate.Limit, 3000; got != want {
		t.Errorf("Want X-RateLimit-Limit %d, got %d", want, got)
	}
	if got, want := res.Rate.Remaining, 2999; got != want {
		t.Errorf("Want X-RateLimit-Remaining %d, got %d", want, got)
	}
	if got, want := res.Rate.Reset, int64(1782929100); got != want {
		t.Errorf("Want X-RateLimit-Reset %d, got %d", want, got)
	}
}

func TestWebsiteAddress(t *testing.T) {
	tests := []struct {
		api string
		web string
	}{
		{"https://api.cursor.com/v1/origin/", "https://cursor.com/codebase/"},
		{"https://api.cursor.com/v1/origin", "https://cursor.com/codebase/"},
		{"https://origin.acme.com/v1/origin/", "https://origin.acme.com/codebase/"},
	}

	for _, test := range tests {
		parsed, _ := url.Parse(test.api)
		if got, want := websiteAddress(parsed), test.web; got != want {
			t.Errorf("Want website address %q, got %q", want, got)
		}
	}
}

func TestEncodeListOptions(t *testing.T) {
	got := encodeListOptions(scm.ListOptions{Size: 50, URL: "tok_abc"})
	want := "pageSize=50&pageToken=tok_abc"
	if got != want {
		t.Errorf("Want %q, got %q", want, got)
	}
}
