// Copyright 2024 Drone.IO Inc. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !go1.21
// +build !go1.21

// Package scmlogger provides context-aware structured logging for go-scm.
package scmlogger

import "context"

// Logger is a fallback logger for Go toolchains prior to Go 1.21.
type Logger struct{}

// Debug logs a debug message.
func (l *Logger) Debug(_ string, _ ...interface{}) {}

// With returns a logger with additional key-value context.
func (l *Logger) With(_ ...interface{}) *Logger {
	return l
}

// LoggerFunc extracts a Logger from a context.
type LoggerFunc func(ctx context.Context) *Logger

var loggerFunc LoggerFunc

// SetLoggerFunc configures the logger extractor function.
func SetLoggerFunc(f LoggerFunc) {
	loggerFunc = f
}

// GetLogger returns a context-scoped logger.
func GetLogger(ctx context.Context) *Logger {
	if loggerFunc == nil {
		return &Logger{}
	}
	return loggerFunc(ctx).With("namespace", "scm")
}
