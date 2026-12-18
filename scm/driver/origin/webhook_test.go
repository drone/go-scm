// Copyright 2026 Drone.IO Inc. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package origin

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/drone/go-scm/scm"
	"github.com/google/go-cmp/cmp"
	"github.com/h2non/gock"
)

// testKey is a throwaway Ed25519 key pair standing in for an Origin key.
type testKey struct {
	pub  ed25519.PublicKey
	priv ed25519.PrivateKey
}

func newTestKey(t *testing.T) testKey {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	return testKey{pub, priv}
}

// mockKeys registers one response from the JWKS endpoint holding the keys.
func mockKeys(keys ...testKey) {
	list := []map[string]string{}
	for _, k := range keys {
		list = append(list, map[string]string{
			"kty": "OKP",
			"crv": "Ed25519",
			"use": "sig",
			"alg": "EdDSA",
			"kid": "test-key",
			"x":   base64.RawURLEncoding.EncodeToString(k.pub),
		})
	}
	gock.New("https://api.cursor.com").
		Get("/v1/origin/keys").
		Reply(200).
		JSON(map[string]interface{}{"keys": list})
}

// sign returns the webhook-signature header value Origin would send:
// "v1ed," plus the base64 Ed25519 signature of the hex SHA-256 digest.
func sign(key testKey, id string, timestamp int64, body []byte) string {
	digest := webhookDigest(id, timestamp, body)
	sig := ed25519.Sign(key.priv, []byte(digest))
	return signatureVersion + base64.StdEncoding.EncodeToString(sig)
}

func deliveryRequest(key testKey, body []byte) *http.Request {
	return deliveryRequestAt(key, body, time.Now())
}

// deliveryRequestAt builds a signed delivery stamped with the given time.
func deliveryRequestAt(key testKey, body []byte, at time.Time) *http.Request {
	timestamp := at.Unix()
	req, _ := http.NewRequest("POST", "https://harness.example.com/webhook", bytes.NewReader(body))
	req.Header.Set("webhook-id", "whd_01")
	req.Header.Set("webhook-timestamp", strconv.FormatInt(timestamp, 10))
	req.Header.Set("webhook-signature", sign(key, "whd_01", timestamp, body))
	return req
}

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestWebhookPush(t *testing.T) {
	defer gock.Off()

	key := newTestKey(t)
	mockKeys(key)

	client := NewDefault()
	got, err := client.Webhooks.Parse(deliveryRequest(key, readFixture(t, "webhook_push.json")), nil)
	if err != nil {
		t.Fatal(err)
	}

	want := &scm.PushHook{
		Ref:    "refs/heads/main",
		Before: "3b1f9c2d8a7e6f5049c8b7a6d5e4f3a2b1c0d9e8",
		After:  "9a41f0c3d2b8e7f6a5c4d3e2f1b0a9c8d7e6f5a4",
		Forced: true,
		Repo: scm.Repository{
			ID:        "repo_01k2ja2000e0080000000000q4",
			Namespace: "acme",
			Name:      "rocket",
		},
		Commit: scm.Commit{
			Sha:       "9a41f0c3d2b8e7f6a5c4d3e2f1b0a9c8d7e6f5a4",
			Message:   "Add launch telemetry",
			Author:    scm.Signature{Name: "Jane Doe", Email: "jane@acme.dev", Date: time.Date(2026, 8, 1, 9, 30, 0, 0, time.UTC)},
			Committer: scm.Signature{Name: "John Roe", Email: "john@acme.dev", Date: time.Date(2026, 8, 1, 9, 31, 0, 0, time.UTC)},
		},
		Sender: scm.User{ID: "user_01k2ja2000e0080000000000c3", Email: "jane@acme.dev"},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Unexpected Results (-want +got):\n%s", diff)
	}
}

func TestWebhookPush_NoRefUpdates(t *testing.T) {
	defer gock.Off()

	key := newTestKey(t)
	mockKeys(key)

	body := []byte(`{"event":{"type":"repository.pushed","payload":{"refUpdates":[]}}}`)
	client := NewDefault()
	if _, err := client.Webhooks.Parse(deliveryRequest(key, body), nil); err == nil {
		t.Fatal("Expected error for a push without ref updates, got nil")
	}
}

func TestWebhookPullRequest(t *testing.T) {
	tests := []struct {
		event  string
		action scm.Action
	}{
		{"pull_request.created", scm.ActionCreate},
		{"pull_request.reopened", scm.ActionReopen},
		{"pull_request.closed", scm.ActionClose},
		{"pull_request.merged", scm.ActionMerge},
		{"pull_request.head_ref.pushed", scm.ActionSync},
		{"pull_request.published", scm.ActionReviewReady},
		{"pull_request.metadata.updated", scm.ActionUpdate},
		{"pull_request.base_ref.updated", scm.ActionUpdate},
		{"pull_request.stack_parent.updated", scm.ActionUpdate},
	}
	for _, test := range tests {
		t.Run(test.event, func(t *testing.T) {
			defer gock.Off()

			key := newTestKey(t)
			mockKeys(key)

			body := bytes.Replace(readFixture(t, "webhook_pull_request.json"),
				[]byte(`"pull_request.merged"`), []byte(strconv.Quote(test.event)), 1)
			client := NewDefault()
			got, err := client.Webhooks.Parse(deliveryRequest(key, body), nil)
			if err != nil {
				t.Fatal(err)
			}
			hook, ok := got.(*scm.PullRequestHook)
			if !ok {
				t.Fatalf("Want *scm.PullRequestHook, got %T", got)
			}
			if hook.Action != test.action {
				t.Errorf("Want action %v, got %v", test.action, hook.Action)
			}
		})
	}
}

func TestWebhookPullRequest_Fields(t *testing.T) {
	defer gock.Off()

	key := newTestKey(t)
	mockKeys(key)

	client := NewDefault()
	got, err := client.Webhooks.Parse(deliveryRequest(key, readFixture(t, "webhook_pull_request.json")), nil)
	if err != nil {
		t.Fatal(err)
	}

	want := &scm.PullRequestHook{
		Action: scm.ActionMerge,
		Repo: scm.Repository{
			ID:        "repo_01k2ja2000e0080000000000q4",
			Namespace: "acme",
			Name:      "rocket",
		},
		PullRequest: scm.PullRequest{
			Number: 17,
			Title:  "Add launch telemetry",
			Body:   "Adds structured launch telemetry to the ignition path.",
			Sha:    "9a41f0c3d2b8e7f6a5c4d3e2f1b0a9c8d7e6f5a4",
			Source: "add-telemetry",
			Target: "main",
			Link:   "https://cursor.com/codebase/acme/rocket/pull/17",
			Closed: true,
			Merged: true,
			Merge:  "5c4d3e2f1a0b9c8d7e6f5a4b3c2d1e0f9a8b7c6d",
			Head: scm.Reference{
				Name: "add-telemetry",
				Path: "refs/heads/add-telemetry",
				Sha:  "9a41f0c3d2b8e7f6a5c4d3e2f1b0a9c8d7e6f5a4",
			},
			Base: scm.Reference{
				Name: "main",
				Path: "refs/heads/main",
				Sha:  "3b1f9c2d8a7e6f5049c8b7a6d5e4f3a2b1c0d9e8",
			},
			Author:  scm.User{ID: "user_01k2ja2000e0080000000000c3", Email: "jane@acme.dev"},
			Created: time.Date(2026, 8, 1, 9, 30, 0, 0, time.UTC),
			Updated: time.Date(2026, 8, 2, 14, 45, 0, 0, time.UTC),
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Unexpected Results (-want +got):\n%s", diff)
	}
}

func TestWebhook_UnknownEvent(t *testing.T) {
	events := []string{
		"pull_request.unpublished",
		"pull_request.comment.created",
		"repository.check_run.completed",
		"installation.created",
	}
	for _, event := range events {
		t.Run(event, func(t *testing.T) {
			defer gock.Off()

			key := newTestKey(t)
			mockKeys(key)

			body := []byte(`{"event":{"type":` + strconv.Quote(event) + `,"payload":{}}}`)
			client := NewDefault()
			got, err := client.Webhooks.Parse(deliveryRequest(key, body), nil)
			if !errors.Is(err, scm.ErrUnknownEvent) {
				t.Errorf("Want scm.ErrUnknownEvent, got %v", err)
			}
			if got != nil {
				t.Errorf("Want nil hook, got %+v", got)
			}
		})
	}
}

func TestWebhook_TamperedBody(t *testing.T) {
	defer gock.Off()

	key := newTestKey(t)
	mockKeys(key)

	body := readFixture(t, "webhook_push.json")
	req := deliveryRequest(key, body)
	// The headers sign the original body; swap in a modified one.
	tampered := bytes.Replace(body, []byte("refs/heads/main"), []byte("refs/heads/evil"), 1)
	req.Body = io.NopCloser(bytes.NewReader(tampered))

	client := NewDefault()
	got, err := client.Webhooks.Parse(req, nil)
	if !errors.Is(err, scm.ErrSignatureInvalid) {
		t.Fatalf("Want scm.ErrSignatureInvalid, got %v", err)
	}
	if got != nil {
		t.Errorf("Want nil hook, got %+v", got)
	}
}

func TestWebhook_WrongKey(t *testing.T) {
	defer gock.Off()

	signer, published := newTestKey(t), newTestKey(t)
	mockKeys(published)

	client := NewDefault()
	_, err := client.Webhooks.Parse(deliveryRequest(signer, readFixture(t, "webhook_push.json")), nil)
	if !errors.Is(err, scm.ErrSignatureInvalid) {
		t.Fatalf("Want scm.ErrSignatureInvalid, got %v", err)
	}
}

func TestWebhook_BadHeaders(t *testing.T) {
	key := newTestKey(t)
	body := readFixture(t, "webhook_push.json")

	tests := []struct {
		name   string
		mutate func(r *http.Request)
	}{
		{"missing id", func(r *http.Request) { r.Header.Del("webhook-id") }},
		{"missing timestamp", func(r *http.Request) { r.Header.Del("webhook-timestamp") }},
		{"non-numeric timestamp", func(r *http.Request) { r.Header.Set("webhook-timestamp", "yesterday") }},
		{"missing signature", func(r *http.Request) { r.Header.Del("webhook-signature") }},
		{"other signature version", func(r *http.Request) {
			r.Header.Set("webhook-signature", "v1,"+base64.StdEncoding.EncodeToString([]byte("x")))
		}},
		{"signature not base64", func(r *http.Request) { r.Header.Set("webhook-signature", "v1ed,!!!") }},
		{"stale timestamp", func(r *http.Request) {
			old := time.Now().Add(-10 * time.Minute).Unix()
			r.Header.Set("webhook-timestamp", strconv.FormatInt(old, 10))
			r.Header.Set("webhook-signature", sign(key, "whd_01", old, body))
		}},
		{"future timestamp", func(r *http.Request) {
			future := time.Now().Add(10 * time.Minute).Unix()
			r.Header.Set("webhook-timestamp", strconv.FormatInt(future, 10))
			r.Header.Set("webhook-signature", sign(key, "whd_01", future, body))
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			defer gock.Off()
			// A valid key is available, but nothing here should reach it.
			mockKeys(key)

			req := deliveryRequest(key, body)
			test.mutate(req)

			client := NewDefault()
			_, err := client.Webhooks.Parse(req, nil)
			if !errors.Is(err, scm.ErrSignatureInvalid) {
				t.Errorf("Want scm.ErrSignatureInvalid, got %v", err)
			}
			if !gock.IsPending() {
				t.Error("Expected the keys endpoint not to be called for a request that fails header checks")
			}
		})
	}
}

func TestWebhook_MultipleSignatures(t *testing.T) {
	defer gock.Off()

	key := newTestKey(t)
	mockKeys(key)

	body := readFixture(t, "webhook_push.json")
	req := deliveryRequest(key, body)
	good := req.Header.Get("webhook-signature")
	req.Header.Set("webhook-signature", "v1ed,"+base64.StdEncoding.EncodeToString([]byte("bad"))+" "+good)

	client := NewDefault()
	if _, err := client.Webhooks.Parse(req, nil); err != nil {
		t.Fatalf("Want a delivery with one valid signature to pass, got %v", err)
	}
}

func TestWebhook_KeysAreCached(t *testing.T) {
	defer gock.Off()

	key := newTestKey(t)
	mockKeys(key) // answers exactly one request

	client := NewDefault()
	body := readFixture(t, "webhook_push.json")
	for i := 0; i < 2; i++ {
		if _, err := client.Webhooks.Parse(deliveryRequest(key, body), nil); err != nil {
			t.Fatalf("delivery %d: %v", i+1, err)
		}
	}
}

func TestWebhook_KeyRotation(t *testing.T) {
	defer gock.Off()

	oldKey, newKey := newTestKey(t), newTestKey(t)
	mockKeys(oldKey)

	client := NewDefault()
	service := client.Webhooks.(*webhookService)
	body := readFixture(t, "webhook_push.json")
	if _, err := client.Webhooks.Parse(deliveryRequest(oldKey, body), nil); err != nil {
		t.Fatal(err)
	}

	// Origin rotates its key. A delivery signed with the new key fails against
	// the cached set, which triggers a refresh once the throttle has passed.
	mockKeys(newKey)
	later := time.Now().Add(2 * time.Minute)
	service.now = func() time.Time { return later }
	if _, err := client.Webhooks.Parse(deliveryRequestAt(newKey, body, later), nil); err != nil {
		t.Fatalf("Want the rotated key to be picked up, got %v", err)
	}
	if gock.IsPending() {
		t.Error("Expected the refreshed keys to be fetched")
	}
}

func TestWebhook_RefreshIsThrottled(t *testing.T) {
	defer gock.Off()

	key, stranger := newTestKey(t), newTestKey(t)
	mockKeys(key) // only one fetch is allowed

	client := NewDefault()
	body := readFixture(t, "webhook_push.json")
	for i := 0; i < 3; i++ {
		_, err := client.Webhooks.Parse(deliveryRequest(stranger, body), nil)
		if !errors.Is(err, scm.ErrSignatureInvalid) {
			t.Fatalf("delivery %d: want scm.ErrSignatureInvalid, got %v", i+1, err)
		}
	}
}

func TestWebhook_KeysUnavailable(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.cursor.com").
		Get("/v1/origin/keys").
		Reply(500).
		JSON(map[string]interface{}{"code": 13, "message": "internal"})

	key := newTestKey(t)
	client := NewDefault()
	got, err := client.Webhooks.Parse(deliveryRequest(key, readFixture(t, "webhook_push.json")), nil)
	if err == nil {
		t.Fatal("Expected an error when the keys cannot be fetched, got nil")
	}
	if errors.Is(err, scm.ErrSignatureInvalid) {
		t.Errorf("A key fetch failure is not an invalid signature: %v", err)
	}
	if got != nil {
		t.Errorf("Want nil hook, got %+v", got)
	}
}

func TestWebhook_StaleKeysUsedWhenRefreshFails(t *testing.T) {
	defer gock.Off()

	key := newTestKey(t)
	mockKeys(key)

	client := NewDefault()
	service := client.Webhooks.(*webhookService)
	body := readFixture(t, "webhook_push.json")
	if _, err := client.Webhooks.Parse(deliveryRequest(key, body), nil); err != nil {
		t.Fatal(err)
	}

	// The cache is past its TTL but inside the stale window, and Origin is down.
	gock.New("https://api.cursor.com").Get("/v1/origin/keys").Reply(503)
	later := time.Now().Add(keysTTL + time.Minute)
	service.now = func() time.Time { return later }
	if _, err := client.Webhooks.Parse(deliveryRequestAt(key, body, later), nil); err != nil {
		t.Fatalf("Want the last good keys to be used, got %v", err)
	}
}

func TestWebhook_InvalidJSONAfterValidSignature(t *testing.T) {
	defer gock.Off()

	key := newTestKey(t)
	mockKeys(key)

	client := NewDefault()
	got, err := client.Webhooks.Parse(deliveryRequest(key, []byte("not json")), nil)
	if err == nil {
		t.Fatal("Expected a JSON error, got nil")
	}
	if errors.Is(err, scm.ErrSignatureInvalid) {
		t.Errorf("The signature was valid; got %v", err)
	}
	if got != nil {
		t.Errorf("Want nil hook, got %+v", got)
	}
}

func TestWebhook_NilBody(t *testing.T) {
	req, _ := http.NewRequest("POST", "https://harness.example.com/webhook", nil)
	req.Body = nil

	client := NewDefault()
	if _, err := client.Webhooks.Parse(req, nil); !errors.Is(err, scm.ErrSignatureInvalid) {
		t.Errorf("Want scm.ErrSignatureInvalid, got %v", err)
	}
}
