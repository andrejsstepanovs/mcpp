//go:build testserver
// +build testserver

// Package main provides build constraints to isolate test server dependencies.
// This file ensures that the tools package is only built when the testserver
// build tag is specified, preventing contamination of the main library.
package main