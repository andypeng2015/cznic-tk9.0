//go:build !windows

// Copyright 2026 The tk9.0-go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package themedetector

import (
	"context"
	"os"
	"os/exec"
	"strings"

	"golang.org/x/sys/unix"
)

type cmdExecutor struct {
	application string
	arguments   []string
}

func (me *cmdExecutor) Applicable() bool {
	_, err := os.Stat(me.application)
	if err != nil {
		return false
	}
	if unix.Access(me.application, unix.X_OK) != nil {
		return false
	}
	return true
}

func (me *cmdExecutor) Execute(ctx context.Context) (string, error) {
	cmd := exec.CommandContext(ctx, me.application, me.arguments...)
	res, err := cmd.CombinedOutput()
	if err != nil {
		return strings.TrimSpace(string(res)), err
	}
	return strings.TrimSpace(string(res)), nil
}
