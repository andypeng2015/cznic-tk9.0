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

var _ themeReader = (*gdbusReader)(nil)

// the following gdbus query provides the information if gdbus is available
// gdbus call --session \
//   --dest=org.freedesktop.portal.Desktop \
//   --object-path=/org/freedesktop/portal/desktop \
//   --method=org.freedesktop.portal.Settings.Read \
//   org.freedesktop.appearance \
//   color-scheme
// see [documentation](https://flatpak.github.io/xdg-desktop-portal/docs/doc-org.freedesktop.portal.Settings.html)

type gdbusReader struct {
	name     string
	executor cmdExecutor
}

func (me *gdbusReader) Applicable() bool {
	return me.executor.Applicable()
}
func (me *gdbusReader) Read(ctx context.Context) readResult {
	result, err := me.executor.Execute(ctx)
	if err != nil {
		return readResult{
			Name:  me.name,
			Theme: UnknownTheme,
			Err:   fmt.Errorf("%w: stderr '%v'", ErrorUnexpectedValue, result),
		}
	}
	switch result {
	case "(<<uint32 0>>,)":
		return readResult{
			Name:  me.name,
			Theme: NoPreferredTheme,
		}
	case "(<<uint32 1>>,)":
		return readResult{
			Name:  me.name,
			Theme: DarkTheme,
		}
	case "(<<uint32 2>>,)":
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
	r := &gdbusReader{
		name: "gdbusReader",
		executor: cmdExecutor{
			application: "/usr/bin/gdbus",
			arguments: []string{
				"call",
				"--session",
				"--dest=org.freedesktop.portal.Desktop",
				"--object-path=/org/freedesktop/portal/desktop",
				"--method=org.freedesktop.portal.Settings.Read",
				"org.freedesktop.appearance",
				"color-scheme",
			},
		},
	}
	if r.Applicable() {
		if _, ok := availableReaders[r.name]; !ok {
			availableReaders[r.name] = r
		} else {
			log.Fatalf("ThemeReader %v is already registerred", r.name)
		}
	}
}
