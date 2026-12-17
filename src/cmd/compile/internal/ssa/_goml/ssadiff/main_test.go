// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"strings"
	"testing"
)

func TestComparePasses(t *testing.T) {
	a := "SSA-PASS\ta\tf\topt\tfirst\n"
	b := "SSA-PASS\ta\tf\tlower\tsecond\n"
	c := "SSA-PASS\tb\tg\topt\tthird\n"
	want := passTrace([]byte("# a\n" + a + b + "# b\n" + c))
	if len(want) != 3 {
		t.Fatalf("trace %q", want)
	}
	if err := comparePasses(want, passTrace([]byte(c+a+b))); err != nil {
		t.Error(err)
	}
	for _, different := range []string{b + a + c, a + b, strings.Replace(a, "first", "different", 1) + b + c} {
		if err := comparePasses(want, passTrace([]byte(different))); err == nil {
			t.Errorf("missed divergence in %q", different)
		}
	}
}
