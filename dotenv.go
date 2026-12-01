// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: MIT

// Package dotenv wraps the joho/godotenv package to load environment files.
//
// The env must be one of "development", "test", "production", or "agent".
// The "agent" environment is reserved for the coding agent's local work.
//
// Load reads the following files depending on env. The first file has the
// highest precedence and .env has the lowest:
//
//	Priority  Filename            .gitignore?  Secrets?  Notes
//	Highest   .env.{{env}}.local  Yes          Yes       Environment-specific local overrides
//	2nd       .env.local          Yes          Yes       Local overrides
//	3rd       .env.{{env}}        No           Never     Shared environment-specific variables
//	Lowest    .env                No           Never     Shared for all environments
//
// A file that does not exist is skipped, and so is a name that is not a
// regular file, such as a directory.
//
// # Errors
//
// Load returns ErrMissingEnvironment or ErrUnknownEnvironment for a bad env,
// before it looks at any file.
//
// Load returns ErrClosedDirectory when the directory itself may not be
// searched, as when root runs a command as another user from a directory
// that user is closed out of, such as /root. Nothing has been loaded then. A
// caller that should take its settings from the process environment and its
// flags in that case can ignore it:
//
//	if err := dotenv.Load(env); err != nil && !errors.Is(err, dotenv.ErrClosedDirectory) {
//		return err
//	}
//
// Any other failure to stat, read, or parse a file that is there is returned
// wrapped with the file's name, and errors.Is matches its cause, such as
// fs.ErrPermission for a file that may not be read. Loading stops at that
// file: the files of higher precedence have already been applied, and those
// of lower precedence have not. ErrClosedDirectory also matches
// fs.ErrPermission, so test for it first.
//
// Load never overwrites a variable that is already set, even if it is empty.
// The real process environment always wins over every file, and the first
// file in the table above that defines a key wins over the later ones.
//
// Variable references such as ${NAME} are expanded by godotenv, which sees
// only the keys defined earlier in the same file. A reference to a key from
// another file, or from the process environment, expands to the empty string.
//
// WARNING: we are incompatible with bkeepers/dotenv since we load `.env.local` in test.
// Read https://github.com/bkeepers/dotenv/issues/418 for the history of this decision.
package dotenv

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/joho/godotenv"
)

// Loader loads environment files from a filesystem into the process environment.
type Loader struct {
	fsys fs.FS
}

// New creates a loader that reads environment files from the root of fsys.
// The filesystem must not be nil.
func New(fsys fs.FS) *Loader {
	return &Loader{fsys: fsys}
}

// Load loads environment files from the working directory.
// See the package documentation for supported environments and precedence.
func Load(env string) error {
	return New(os.DirFS(".")).Load(env)
}

// Load uses the joho/godotenv parser to load environment files from the
// root of the loader's filesystem. See the package documentation for
// supported environments and precedence.
func (l *Loader) Load(env string) error {
	if env == "" {
		return ErrMissingEnvironment
	}
	if env != "development" && env != "test" && env != "production" && env != "agent" {
		return ErrUnknownEnvironment
	}

	// Looking up "." needs search permission on the root, as every name in
	// it does. Refused, the root is closed to us, as when root runs the
	// command as another user from /root. Report it before loading anything,
	// so that a caller that ignores it is left with an untouched environment.
	if _, err := fs.Stat(l.fsys, "."); errors.Is(err, fs.ErrPermission) {
		return fmt.Errorf("%w: %w", ErrClosedDirectory, err)
	}

	for _, path := range []string{
		".env." + env + ".local", // highest priority: .env.{{env}}.local
		".env.local",             // 2nd     priority: .env.local
		".env." + env,            // 3rd     priority: .env.{{env}}
		".env",                   // lowest  priority: .env
	} {
		sb, err := fs.Stat(l.fsys, path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if !sb.Mode().IsRegular() {
			continue
		}
		data, err := fs.ReadFile(l.fsys, path)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		values, err := godotenv.UnmarshalBytes(data)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		for key, value := range values {
			if _, exists := os.LookupEnv(key); exists {
				continue
			}
			if err := os.Setenv(key, value); err != nil {
				return fmt.Errorf("%s: %s: %w", path, key, err)
			}
		}
	}

	return nil
}
