// Copyright 2026 The tk9.0-go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package themedetector provides information which theme is preferred by the user
//
// To make the extension available in an application:
//
//	import "modernc.org/tk9.0/extension/themedetector"
//
// See the [modernc.org/tk9.0.Extension] documentation for information about
// initalizing extensions at runtime.
//
// [modernc.org/tk9.0.Extension]: https://pkg.go.dev/modernc.org/tk9.0#Extension
package themedetector // import "modernc.org/tk9.0/extensions/themedetector"

import (
	"context"
	"fmt"
	"time"

	tk "modernc.org/tk9.0"
)

var (
	_ tk.Extension = (*extension)(nil)

	ctx         tk.ExtensionContext
	initialized bool
)

func init() {
	tk.RegisterExtension("themedetector", newExtension())
}

type extension struct{}

func newExtension() *extension {
	return &extension{}
}

func (e *extension) Initialize(context tk.ExtensionContext) error {
	defer func() {
		initialized = true
	}()

	if initialized {
		return nil
	}

	ctx = context // initialize the "global" context
	return nil
}

type ThemePreference int8

const (
	UnknownTheme ThemePreference = iota
	LightTheme
	DarkTheme
	NoPreferredTheme
)

var (
	ErrorNoReader        error = fmt.Errorf("no reader available")
	ErrorUnexpectedValue error = fmt.Errorf("received an unexpected value during read")
)

var ReaderTimeout time.Duration

type readResult struct {
	Name  string
	Theme ThemePreference
	Err   error
}

type themeReader interface {
	Applicable() bool
	Read(context.Context) readResult
}

var availableReaders map[string]themeReader = make(map[string]themeReader)

func GetPreference() (ThemePreference, error) {
	if len(availableReaders) == 0 {
		return UnknownTheme, ErrorNoReader
	}
	results := make(map[string]readResult)
	for readerName, reader := range availableReaders {
		ctx, cancel := context.WithTimeout(context.Background(), ReaderTimeout)
		defer cancel()
		results[readerName] = reader.Read(ctx)
	}
	var possibleErrors error
	var foundTheme ThemePreference
	for _, res := range results {
		if res.Err != nil {
			if possibleErrors == nil {
				possibleErrors = res.Err
			} else {
				possibleErrors = fmt.Errorf("%w; %v had error %v", possibleErrors, res.Name, res.Err.Error())
			}
		} else {
			foundTheme = res.Theme
		}
	}
	return foundTheme, possibleErrors
}
