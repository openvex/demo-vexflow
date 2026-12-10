// SPDX-FileCopyrightText: Copyright 2026 The OpenVEX Authors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		config  string
		expect  string
		mustErr bool
	}{
		{"default-greeting", "people: [ada lovelace, grace]", "Hello, Ada Lovelace!\nHello, Grace!\n", false},
		{"greeting", "greeting: hola\npeople:\n  - frida\n", "Hola, Frida!\n", false},
		{"nobody", "greeting: hi", "", false},
		{"not-yaml", "people: [", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var out bytes.Buffer
			err := run([]string{"-"}, strings.NewReader(tc.config), &out)
			if tc.mustErr {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if out.String() != tc.expect {
				t.Fatalf("expected %q, got %q", tc.expect, out.String())
			}
		})
	}

	if err := run([]string{"testdata/missing.yaml"}, nil, &bytes.Buffer{}); err == nil {
		t.Fatal("expected an error opening a missing file")
	}
}
