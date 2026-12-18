// Copyright 2026 Drone.IO Inc. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package origin

import (
	"net/url"
	"strconv"

	"github.com/drone/go-scm/scm"
)

// encodeListOptions encodes Origin cursor pagination parameters.
// Origin page tokens are opaque strings passed via opts.URL.
func encodeListOptions(opts scm.ListOptions) string {
	params := url.Values{}
	if opts.Size != 0 {
		params.Set("pageSize", strconv.Itoa(opts.Size))
	}
	if opts.URL != "" {
		params.Set("pageToken", opts.URL)
	}
	return params.Encode()
}

// setNextPageToken records an opaque Origin nextPageToken on the Response.
func setNextPageToken(res *scm.Response, nextToken string) {
	if res != nil && nextToken != "" {
		res.Page.NextURL = nextToken
	}
}
