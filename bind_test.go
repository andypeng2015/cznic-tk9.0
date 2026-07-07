// Copyright 2026 The tk9.0-go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package tk9_0 // import "modernc.org/tk9.0"

import (
	"strings"
	"testing"
)

// TestBindAppend verifies that append-mode handlers emit the Tcl/Tk "+" prefix
// while replace-mode handlers do not, for both the [Bind]/[BindAppend]
// (late-bound, with event substitutions) and the
// [TextWidget.TagBind]/[TextWidget.TagBindAppend] (non late-bound) forms.
//
// The test is display-free and does not initialize Tk; the end-to-end firing
// behavior (append keeps existing bindings, replace discards them) is
// exercised visually by _examples/bindappend.go under the builder.
func TestBindAppend(t *testing.T) {
	handler := func(*Event) {}

	// Late-bound form, as produced by Bind/BindAppend.
	replaceLate := Command(handler).(*eventHandler)
	replaceLate.tcl = ""
	replaceLate.lateBind = true
	if s := replaceLate.optionString(nil); strings.Contains(s, "+eventDispatcher") {
		t.Errorf("Bind (replace) must not use +: %q", s)
	}

	appendLate := Command(handler).(*eventHandler)
	appendLate.tcl = ""
	appendLate.lateBind = true
	appendLate.appendMode = true
	if s := appendLate.optionString(nil); !strings.Contains(s, "{+eventDispatcher") {
		t.Errorf("BindAppend must prefix the script with +: %q", s)
	}

	// Non late-bound form, as produced by TagBind/TagBindAppend.
	replaceTag := newEventHandler("", handler)
	if s := replaceTag.optionString(nil); strings.Contains(s, "+eventDispatcher") {
		t.Errorf("TagBind (replace) must not use +: %q", s)
	}

	appendTag := newEventHandler("", handler)
	appendTag.appendMode = true
	if s := appendTag.optionString(nil); !strings.Contains(s, "{+eventDispatcher") {
		t.Errorf("TagBindAppend must prefix the script with +: %q", s)
	}
}
