// Copyright 2026 The tk9.0-go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// # Overview
//
// Package themedetector provides information which theme is preferred by the user.
// There are four possible results that are exposed as ThemePreference:
//   - UnknownTheme -- The extension was unable to determine the theme preference
//   - LightTheme -- The extension detected a preference for a light theme
//   - DarkTheme -- The extension detected a preference for a dark theme
//   - NoPreferredTheme -- The extension detected that there is no preference for any theme
//
// Under the hood, this package calls os/exec to run commandline applications with a timout configured by [ReaderTimeout].
// If you receive sigkill errors, try to increase the [ReaderTimeout] and see if this helps.
//
// # Working OS's
//
//   - Windows
//   - Mac (darwin)
//   - on some Linux desktop environments
//
// # Implementation on Windows
//
// The extensions reads the Registry key AppsUseLightTheme within HKCU\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize.
// If that key does not exist, the the key SystemUsesLightTheme within HKCU\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize.
// If this key does not exist, then we return UnknownTheme.
// Otherwise the theme is derived from the read keys.
//
// # Implementation on Mac
//
// The extension calls the application defaults and queries the key AppleInterfaceStyle in the domain 'Apple Global Domain'.
// If that key does not exist, then mac uses a light theme.
// If that key exists, currently it reports 'Dark' and mac is configured to use a dark theme.
//
// # Constraints on Linux
//
// Currently on Linux the provided reader queries the gdbus interface to read the preference.
// If the desktop environment correctly exposes the information on the gdbus then the extension will work.
// The following command lind snippet can be used to determine if the information is exposed:
//
//	gdbus call --session \
//	  --dest=org.freedesktop.portal.Desktop \
//	  --object-path=/org/freedesktop/portal/desktop \
//	  --method=org.freedesktop.portal.Settings.Read \
//	  org.freedesktop.appearance \
//	  color-scheme
//
// As there are many other possible ways to determine the information that are dependant on the desktop environment please feel free to file an issue.
// Apart from the gdbus interface the information might be provided via gsettings or dconf or any other possible interface.
//
// # Interfacing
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
	"errors"
	"fmt"
	"slices"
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
	UnknownTheme     ThemePreference = iota // The extension was unable to determine the theme
	LightTheme                              // The extension detected a light theme preference
	DarkTheme                               // The extension detected a dark theme preference
	NoPreferredTheme                        // The extension detected that the system has not been configured with a preferred theme
)

// Errors
var (
	ErrorNoReader          error = fmt.Errorf("no reader available")                       // No reader is available on the current system
	ErrorUnexpectedValue   error = fmt.Errorf("received an unexpected value during read")  // A reader received a value that was not anticipated
	ErrorReadingPreference error = fmt.Errorf("there was an error reading the preference") // An error occurred reading the preference
)

// The reader timeout is applied when running the actual readers.
var ReaderTimeout time.Duration = 2000 * time.Millisecond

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

// The function iterates all available readers and queries them for theme preferences.
// All results of the available readers are collected, and iterated.
// Errors are collected and surfaced to the caller.
// The last detected theme is currently returned.
func GetPreference() (ThemePreference, error) {
	if len(availableReaders) == 0 {
		return UnknownTheme, ErrorNoReader
	}
	results := make(map[string]readResult)
	readReaders := make([]string, 0)
	for readerName, reader := range availableReaders {
		ctx, cancel := context.WithTimeout(context.Background(), ReaderTimeout)
		defer cancel()
		results[readerName] = reader.Read(ctx)
		readReaders = append(readReaders, readerName)
	}
	slices.Sort(readReaders)
	possibleErrors := []error{ErrorReadingPreference}
	var foundTheme ThemePreference
	for _, reader := range readReaders {
		if res := results[reader]; res.Err == nil {
			foundTheme = res.Theme
			if foundTheme == DarkTheme || foundTheme == LightTheme {
				break
			}
		}
	}
	for _, reader := range readReaders {
		if res := results[reader]; res.Err != nil {
			possibleErrors = append(possibleErrors, fmt.Errorf("%v encountered an error: %w", res.Name, res.Err))
		}
	}
	var returnErrors error
	if len(possibleErrors) > 1 {
		returnErrors = errors.Join(possibleErrors...)
	}
	return foundTheme, returnErrors
}
