// Copyright 2026 Drone.IO Inc. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package origin

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/drone/go-scm/scm"
)

const (
	// maxWebhookBody caps how much of a delivery body is read.
	maxWebhookBody = 10 << 20

	// signatureVersion prefixes the signature in the webhook-signature
	// header. Origin signs a SHA-256 digest with Ed25519 under this tag.
	signatureVersion = "v1ed,"

	// timestampTolerance is how far webhook-timestamp may be from now.
	timestampTolerance = 5 * time.Minute

	// keysTTL is how long a fetched key set is reused, matching the
	// max-age Origin sends on the keys endpoint. keysStaleTTL is how long
	// the last good set may still be used when a refresh fails.
	keysTTL      = 10 * time.Minute
	keysStaleTTL = 10 * time.Minute

	// minKeyRefresh limits how often an unverifiable signature may force a
	// key refresh, so forged traffic cannot make us hammer Origin.
	minKeyRefresh = time.Minute
)

// webhookService verifies and parses Origin webhook deliveries.
//
// Origin signs deliveries with Ed25519 keys published as a JWKS, rather than
// with a shared secret, so the scm.SecretFunc passed to Parse is not used.
// Origin delivers at least once; deduplicating on the webhook-id header is
// the caller's responsibility.
type webhookService struct {
	client *wrapper

	// now returns the current time; tests replace it.
	now func() time.Time

	mu        sync.Mutex
	keys      []ed25519.PublicKey
	fetched   time.Time // last successful key fetch
	attempted time.Time // last key fetch attempt
}

func (s *webhookService) clock() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}

// Parse verifies the signature of an Origin webhook delivery against the raw
// request body and returns the matching scm hook. A delivery that fails
// verification returns scm.ErrSignatureInvalid, and an event type that has no
// scm equivalent returns scm.ErrUnknownEvent.
func (s *webhookService) Parse(req *http.Request, _ scm.SecretFunc) (scm.Webhook, error) {
	if req.Body == nil {
		return nil, scm.ErrSignatureInvalid
	}
	// The signature covers the raw bytes, so read them before any parsing.
	body, err := io.ReadAll(io.LimitReader(req.Body, maxWebhookBody+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxWebhookBody {
		return nil, errors.New("origin: webhook body is too large")
	}

	id := req.Header.Get("webhook-id")
	timestamp, err := strconv.ParseInt(req.Header.Get("webhook-timestamp"), 10, 64)
	signatures := parseSignatures(req.Header.Get("webhook-signature"))
	if id == "" || err != nil || len(signatures) == 0 {
		return nil, scm.ErrSignatureInvalid
	}
	age := s.clock().Sub(time.Unix(timestamp, 0))
	if age > timestampTolerance || age < -timestampTolerance {
		return nil, scm.ErrSignatureInvalid
	}

	digest := webhookDigest(id, timestamp, body)
	ok, err := s.verify(req.Context(), digest, signatures)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, scm.ErrSignatureInvalid
	}

	// Only now is the body trusted.
	envelope := new(webhookEnvelope)
	if err := json.Unmarshal(body, envelope); err != nil {
		return nil, err
	}
	return convertWebhook(envelope.Event.Type, envelope.Event.Payload)
}

// verify reports whether any signature is valid for the digest under any
// active Origin key. Signatures carry no key ID, so every key is tried. When
// none matches, the keys are refreshed once, which picks up a rotation.
func (s *webhookService) verify(ctx context.Context, digest string, signatures [][]byte) (bool, error) {
	keys, err := s.publicKeys(ctx, false)
	if err != nil {
		return false, err
	}
	if verifyAny(keys, digest, signatures) {
		return true, nil
	}
	keys, err = s.publicKeys(ctx, true)
	if err != nil {
		return false, err
	}
	return verifyAny(keys, digest, signatures), nil
}

func verifyAny(keys []ed25519.PublicKey, digest string, signatures [][]byte) bool {
	for _, key := range keys {
		for _, sig := range signatures {
			if ed25519.Verify(key, []byte(digest), sig) {
				return true
			}
		}
	}
	return false
}

// publicKeys returns Origin's active signing keys, fetching them when the
// cache is empty or older than keysTTL. With force set it refetches early,
// but no more than once per minKeyRefresh. If a fetch fails, the last good
// keys are still used for up to keysStaleTTL beyond their TTL.
func (s *webhookService) publicKeys(ctx context.Context, force bool) ([]ed25519.PublicKey, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.clock()
	if len(s.keys) > 0 {
		if !force && now.Sub(s.fetched) < keysTTL {
			return s.keys, nil
		}
		if force && now.Sub(s.attempted) < minKeyRefresh {
			return s.keys, nil
		}
	}

	s.attempted = now
	keys, err := s.fetchKeys(ctx)
	if err != nil {
		if len(s.keys) > 0 && now.Sub(s.fetched) < keysTTL+keysStaleTTL {
			return s.keys, nil
		}
		return nil, err
	}
	s.keys, s.fetched = keys, now
	return keys, nil
}

// fetchKeys reads the Ed25519 keys from Origin's unauthenticated JWKS endpoint.
func (s *webhookService) fetchKeys(ctx context.Context) ([]ed25519.PublicKey, error) {
	out := new(jwks)
	if _, err := s.client.do(ctx, "GET", "keys", nil, out); err != nil {
		return nil, fmt.Errorf("origin: fetching webhook signing keys: %w", err)
	}
	keys := make([]ed25519.PublicKey, 0, len(out.Keys))
	for _, k := range out.Keys {
		if k.Kty != "OKP" || k.Crv != "Ed25519" {
			continue
		}
		raw, err := base64.RawURLEncoding.DecodeString(k.X)
		if err != nil || len(raw) != ed25519.PublicKeySize {
			continue
		}
		keys = append(keys, ed25519.PublicKey(raw))
	}
	if len(keys) == 0 {
		return nil, errors.New("origin: no usable webhook signing keys")
	}
	return keys, nil
}

// webhookDigest is the value Origin signs:
// lowercase hex of SHA-256("<webhook-id>.<webhook-timestamp>.<raw body>").
func webhookDigest(id string, timestamp int64, body []byte) string {
	h := sha256.New()
	h.Write([]byte(id + "." + strconv.FormatInt(timestamp, 10) + "."))
	h.Write(body)
	return hex.EncodeToString(h.Sum(nil))
}

// parseSignatures extracts the v1ed signatures from the space-separated
// webhook-signature header, ignoring other versions and malformed values.
func parseSignatures(header string) [][]byte {
	var out [][]byte
	for _, field := range strings.Fields(header) {
		if !strings.HasPrefix(field, signatureVersion) {
			continue
		}
		sig, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(field, signatureVersion))
		if err != nil {
			continue
		}
		out = append(out, sig)
	}
	return out
}

// convertWebhook turns a verified event into the matching scm hook.
func convertWebhook(eventType string, payload json.RawMessage) (scm.Webhook, error) {
	switch eventType {
	case "repository.pushed":
		return convertPushHook(payload)
	case "pull_request.created":
		return convertPullRequestHook(payload, scm.ActionCreate)
	case "pull_request.reopened":
		return convertPullRequestHook(payload, scm.ActionReopen)
	case "pull_request.closed":
		return convertPullRequestHook(payload, scm.ActionClose)
	case "pull_request.merged":
		return convertPullRequestHook(payload, scm.ActionMerge)
	case "pull_request.head_ref.pushed":
		return convertPullRequestHook(payload, scm.ActionSync)
	case "pull_request.published":
		return convertPullRequestHook(payload, scm.ActionReviewReady)
	case "pull_request.metadata.updated",
		"pull_request.base_ref.updated",
		"pull_request.stack_parent.updated":
		return convertPullRequestHook(payload, scm.ActionUpdate)
	}
	return nil, scm.ErrUnknownEvent
}

// convertPushHook maps repository.pushed. One push can update several refs;
// scm.PushHook describes one, so only the first ref update is reported.
func convertPushHook(payload json.RawMessage) (scm.Webhook, error) {
	in := new(pushPayload)
	if err := json.Unmarshal(payload, in); err != nil {
		return nil, err
	}
	if len(in.RefUpdates) == 0 {
		return nil, errors.New("origin: push event has no ref updates")
	}
	update := in.RefUpdates[0]

	commit := scm.Commit{Sha: update.After}
	if hc := update.HeadCommit; hc != nil {
		commit = scm.Commit{
			Sha:       hc.Sha,
			Message:   hc.Message,
			Author:    convertSignature(hc.Author),
			Committer: convertSignature(hc.Committer),
		}
	}
	return &scm.PushHook{
		Ref:    update.Ref,
		Before: update.Before,
		After:  update.After,
		Forced: update.Forced,
		Repo:   convertWebhookRepository(in.Repository),
		Commit: commit,
		Sender: convertActor(in.Pusher),
	}, nil
}

// convertPullRequestHook maps the pull_request.* lifecycle events. The payload
// does not say who performed the action, so Sender is left empty.
func convertPullRequestHook(payload json.RawMessage, action scm.Action) (scm.Webhook, error) {
	in := new(pullRequestPayload)
	if err := json.Unmarshal(payload, in); err != nil {
		return nil, err
	}
	pr, err := convertPullRequest(&in.PullRequest)
	if err != nil {
		return nil, err
	}
	return &scm.PullRequestHook{
		Action:      action,
		Repo:        convertWebhookRepository(in.Repository),
		PullRequest: *pr,
	}, nil
}

func convertWebhookRepository(from webhookRepository) scm.Repository {
	return scm.Repository{
		ID:        from.ID,
		Namespace: from.Owner.Slug,
		Name:      from.Name,
	}
}

func convertSignature(from signature) scm.Signature {
	return scm.Signature{
		Name:  from.Name,
		Email: from.Email,
		Date:  from.Date,
	}
}

type jwks struct {
	Keys []struct {
		Kty string `json:"kty"`
		Crv string `json:"crv"`
		X   string `json:"x"`
	} `json:"keys"`
}

type webhookEnvelope struct {
	Event struct {
		Type    string          `json:"type"`
		Payload json.RawMessage `json:"payload"`
	} `json:"event"`
}

type webhookRepository struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Owner struct {
		Slug string `json:"slug"`
	} `json:"owner"`
}

type pushPayload struct {
	Repository webhookRepository `json:"repository"`
	RefUpdates []*struct {
		Ref        string `json:"ref"`
		Before     string `json:"before"`
		After      string `json:"after"`
		Forced     bool   `json:"forced"`
		HeadCommit *struct {
			Sha       string    `json:"sha"`
			Author    signature `json:"author"`
			Committer signature `json:"committer"`
			Message   string    `json:"message"`
		} `json:"headCommit"`
	} `json:"refUpdates"`
	Pusher actor `json:"pusher"`
}

type pullRequestPayload struct {
	Repository  webhookRepository `json:"repository"`
	PullRequest pullRequest       `json:"pullRequest"`
}
