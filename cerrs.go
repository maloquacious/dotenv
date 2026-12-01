// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: MIT

package dotenv

// Error is a string that implements the error interface, allowing sentinel
// errors to be declared as untyped constants.
type Error string

// Error implements the error interface.
func (e Error) Error() string { return string(e) }

const (
	// ErrMissingEnvironment is returned when env is the empty string.
	ErrMissingEnvironment = Error("missing environment")

	// ErrUnknownEnvironment is returned when env is not one of
	// "development", "test", "production", or "agent". The match is
	// case-sensitive.
	ErrUnknownEnvironment = Error("unknown environment")

	// ErrClosedDirectory is returned when the directory that holds the
	// environment files may not be searched, as when root runs a command
	// as another user from /root. No file has been loaded when it is
	// returned, so the process environment is unchanged.
	//
	// The error also wraps the underlying *fs.PathError, so errors.Is
	// reports it as fs.ErrPermission too. A caller that wants to carry on
	// without the files must test for ErrClosedDirectory, not
	// fs.ErrPermission, which also matches a single unreadable file.
	ErrClosedDirectory = Error("closed directory")
)
