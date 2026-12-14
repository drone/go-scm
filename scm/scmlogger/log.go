// Copyright 2024 Drone.IO Inc. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build go1.21
// +build go1.21

// Package scmlogger provides context-aware structured logging for go-scm.
package scmlogger

import (
	"context"
	"log/slog"
)

type LoggerFunc func(ctx context.Context) *slog.Logger

var loggerFunc LoggerFunc

func SetLoggerFunc(f LoggerFunc) {
	loggerFunc = f
}

func GetLogger(ctx context.Context) *slog.Logger {
	if loggerFunc == nil {
		return slog.Default()
	}
	return loggerFunc(ctx).With("namespace", "scm")
}

type noopLogger struct{}

func (l *noopLogger) Log(_ string, _ ...interface{}) {}
