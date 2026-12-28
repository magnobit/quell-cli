// Copyright 2026 Magnobit. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func runCLI(args ...string) (stdout, stderr string, err error) {
	var out, errOut bytes.Buffer
	root := newRootCmd()
	root.SetArgs(args)
	root.SetOut(&out)
	root.SetErr(&errOut)
	err = root.ExecuteContext(context.Background())
	return out.String(), errOut.String(), err
}

// A redirected program must be the program and nothing else.
func TestCompile_StdoutHoldsOnlyTheProgram(t *testing.T) {
	src := write(t, "a.quell", "H 0\nH 0\nX 0\nMEASURE\n")
	out, notes, err := runCLI("compile", "--target", "qiskit", src)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "Optimizer:") || !strings.Contains(out, "qiskit") {
		t.Errorf("stdout:\n%s", out)
	}
	if !strings.Contains(notes, "Optimizer:") {
		t.Errorf("the notes are gone: %q", notes)
	}
}

func TestLoadConfig_BadFileIsAnError(t *testing.T) {
	t.Chdir(t.TempDir())
	if cfg, err := loadConfigFrom(""); err != nil || cfg.Backend != "local" {
		t.Fatalf("no file: %+v %v", cfg, err)
	}
	good := write(t, "c.yml", "local:\n  shots: 3\n")
	if cfg, err := loadConfigFrom(good); err != nil || cfg.Local.Shots != 3 {
		t.Fatalf("good file: %+v %v", cfg, err)
	}
	for name, path := range map[string]string{"missing": good + ".missing", "malformed": write(t, "c.yml", "local: [shots")} {
		if _, err := loadConfigFrom(path); err == nil || !strings.Contains(err.Error(), path) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := os.WriteFile("quell.config.yaml", []byte("local: [shots"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadConfigFrom(""); err == nil {
		t.Error("a malformed quell.config.yaml was ignored")
	}
}

func TestAssure(t *testing.T) {
	const bell = `H 0\nCNOT 0 1\nMEASURE`
	out, _, err := runCLI("assure", write(t, "r.json", `{"action":"verify","code":"`+bell+`","candidate":"`+bell+`"}`))
	var got struct {
		Schema string
		Data   struct{ Status string }
	}
	if err != nil || json.Unmarshal([]byte(out), &got) != nil || got.Schema != "quell-assurance-v1" || got.Data.Status == "" {
		t.Errorf("same program: %v %s", err, out)
	}
	if _, _, err := runCLI("assure", write(t, "r.json", `{"action":"verify","code":"`+bell+`","candidate":"X 0\nCNOT 0 1\nMEASURE"}`)); err == nil {
		t.Error("a different program passed")
	}
	if _, _, err := runCLI("assure", write(t, "r.json", `{"action":"verify","cod":""}`)); err == nil {
		t.Error("a misspelled field was ignored")
	}
}
