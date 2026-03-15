//go:build darwin

// Copyright 2026 The tk9.0-go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package themedetector

import (
	"context"
	"fmt"
	"log"
)

var _ themeReader = (*macDefaultsReader)(nil)

type macDefaultsReader struct {
	name     string
	executor cmdExecutor
}

func (me *macDefaultsReader) Applicable() bool {
	return me.executor.Applicable()
}
func (me *macDefaultsReader) Read(ctx context.Context) readResult {
	result, err := me.executor.Execute(ctx)
	if err != nil {
		return readResult{
			Name:  me.name,
			Theme: LightTheme,
			Err:   nil,
		}
	}
	switch result {
	case "Dark":
		return readResult{
			Name:  me.name,
			Theme: DarkTheme,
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
	r := &macDefaultsReader{
		name: "macDefaultsReader",
		executor: cmdExecutor{
			application: "/usr/bin/defaults",
			arguments: []string{
				"read",
				"Apple Global Domain",
				"AppleInterfaceStyle",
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
