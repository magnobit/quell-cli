// Copyright 2026 Magnobit. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/magnobit/quell/execute"
	"github.com/spf13/cobra"
)

// version must match the release tag. The release workflow fails the build
// when they disagree, because `go install ...@vX` cannot inject ldflags.
const version = "0.2.1"

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:          "quell",
		Short:        "Quell — backend-agnostic quantum circuit language",
		Long:         "Public CLI for the Quell language. Available targets and execution paths depend on the pinned Quell module and backend capabilities.",
		Version:      version,
		SilenceUsage: true,
	}
	root.SetVersionTemplate("quell {{.Version}}\n")

	root.AddCommand(newRunCmd())
	root.AddCommand(newSimulateCmd())
	root.AddCommand(newCompileCmd())
	root.AddCommand(newInspectCmd())
	root.AddCommand(newDrawCmd())
	root.AddCommand(newStateCmd())
	root.AddCommand(newObserveCmd())
	root.AddCommand(newGradientCmd())
	root.AddCommand(newVQECmd())
	root.AddCommand(newFmtCmd())
	root.AddCommand(newLSPCmd())
	root.AddCommand(newPkgCmd())
	root.AddCommand(newServeCmd())
	root.AddCommand(newAskCmd())
	root.AddCommand(newConvertCmd())
	root.AddCommand(newSDKCmd())
	root.AddCommand(newAssureCmd())
	root.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print the quell version",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("quell " + version)
		},
	})

	return root
}

// loadConfigFrom loads the file at path, or else quell.config.yml/.yaml from
// the current directory when there is one, or else the defaults. A file that
// is there but cannot be used is an error: running with other settings than
// the ones written down would be worse than not running.
func loadConfigFrom(path string) (*execute.Config, error) {
	if path != "" {
		cfg, err := execute.Load(path)
		if err != nil {
			return nil, fmt.Errorf("config %s: %w", path, err)
		}
		return cfg, nil
	}
	for _, p := range []string{"quell.config.yml", "quell.config.yaml"} {
		cfg, err := execute.Load(p)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("config %s: %w", p, err)
		}
		return cfg, nil
	}
	return execute.Default(), nil
}

func readFile(path string) string {
	if !strings.HasSuffix(path, ".quell") && !strings.HasSuffix(path, ".py") {
		fatalf("expected .quell or .py file, got: %s", filepath.Ext(path))
	}
	data, err := os.ReadFile(path)
	must(err, "cannot read file")
	return string(data)
}

func must(err error, msg string) {
	if err != nil {
		fatalf("%s: %v", msg, err)
	}
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "quell: "+format+"\n", args...)
	os.Exit(1)
}
