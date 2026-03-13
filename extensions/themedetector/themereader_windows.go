//go:build windows

// Copyright 2026 The tk9.0-go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package themedetector

import (
	"context"
	"errors"
	"log"

	"golang.org/x/sys/windows/registry"
)

var _ themeReader = (*winRegistryReader)(nil)

type winRegistryReader struct {
	name string
}

func (*winRegistryReader) Applicable() bool {
	return true
}

func (me *winRegistryReader) Read(context.Context) readResult {
	persKey, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, registry.QUERY_VALUE)
	if err != nil {
		return readResult{
			Name:  me.name,
			Theme: UnknownTheme,
			Err:   err,
		}
	}
	defer persKey.Close()
	appsValue, _, err := persKey.GetIntegerValue("AppsUseLightTheme")
	res := readResult{
		Name: me.name,
	}
	if err != nil && !errors.Is(err, registry.ErrNotExist) {
		return readResult{
			Name:  me.name,
			Theme: UnknownTheme,
			Err:   err,
		}
	} else if err != nil && errors.Is(err, registry.ErrNotExist) {
		systemValue, _, err := persKey.GetIntegerValue("SystemUsesLightTheme")
		if err != nil {
			return readResult{
				Name:  me.name,
				Theme: UnknownTheme,
				Err:   err,
			}
		}
		switch systemValue {
		case 0:
			res.Theme = DarkTheme
		case 1:
			res.Theme = LightTheme
		default:
			res.Theme = UnknownTheme
			res.Err = ErrorUnexpectedValue
		}
	} else {
		switch appsValue {
		case 0:
			res.Theme = DarkTheme
		case 1:
			res.Theme = LightTheme
		default:
			res.Theme = UnknownTheme
			res.Err = ErrorUnexpectedValue
		}
	}
	return res
}

func init() {
	r := &winRegistryReader{
		name: "winRegistryReader",
	}
	if r.Applicable() {
		if _, ok := availableReaders[r.name]; !ok {
			availableReaders[r.name] = r
		} else {
			log.Fatalf("ThemeReader %v is already registerred", r.name)
		}
	}
}
