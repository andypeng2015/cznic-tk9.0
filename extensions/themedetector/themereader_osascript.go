//go:build !windows

// Copyright 2026 The tk9.0-go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package themedetector

import (
	"context"
	"fmt"
	"log"
)

var _ themeReader = (*osaScriptReader)(nil)

// OSA Script can be used to get the appropriate information.
// The following commandline invocation returns false for light mode and true for dark mode
// osascript -e 'tell application "System Events" to tell appearance preferences to return dark mode'
type osaScriptReader struct {
	name     string
	executor cmdExecutor
}

func (me *osaScriptReader) Applicable() bool {
	return me.executor.Applicable()
}
func (me *osaScriptReader) Read(ctx context.Context) readResult {
	result, err := me.executor.Execute(ctx)
	if err != nil {
		return readResult{
			Name:  me.name,
			Theme: UnknownTheme,
			Err:   fmt.Errorf("%w: stderr '%v'", ErrorUnexpectedValue, result),
		}
	}
	switch result {
	case "true":
		return readResult{
			Name:  me.name,
			Theme: DarkTheme,
		}
	case "false":
		return readResult{
			Name:  me.name,
			Theme: LightTheme,
		}
	default:
		return readResult{
			Name:  me.name,
			Theme: UnknownTheme,
			Err:   fmt.Errorf("%w; received '%v'", ErrorUnexpectedValue, result),
		}
	}
}

func init() {
	r := &osaScriptReader{
		name: "osaScriptReader",
		executor: cmdExecutor{
			application: "/usr/bin/osascript",
			arguments: []string{
				"-e",
				`tell application "System Events" to tell appearance preferences to return dark mode`,
			},
		},
	}
	if r.Applicable() {
		if r.Applicable() {
			if _, ok := availableReaders[r.name]; !ok {
				availableReaders[r.name] = r
			} else {
				log.Fatalf("ThemeReader %v is already registerred", r.name)
			}
		}
	}
}
