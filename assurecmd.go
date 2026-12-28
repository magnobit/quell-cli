// Copyright 2026 Magnobit. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/magnobit/quell/assurance"
	"github.com/spf13/cobra"
)

const maxAssureRequest = 4 << 20

// newAssureCmd runs an assurance request locally with the pinned Quell module
// and prints the evidence as JSON.
func newAssureCmd() *cobra.Command {
	return &cobra.Command{
		Use:          "assure <request.json>",
		Short:        "Verify, lock, replay or compare programs and print the evidence as JSON",
		Args:         cobra.ExactArgs(1),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			request, err := readAssureRequest(args[0])
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), 90*time.Second)
			defer cancel()
			result, err := assurance.Execute(ctx, request)
			if result.Data != nil {
				if werr := json.NewEncoder(cmd.OutOrStdout()).Encode(result); werr != nil {
					return werr
				}
			}
			if err != nil {
				return err
			}
			if assurance.Rejected(result) {
				return fmt.Errorf("the check failed or could not be established; see the JSON evidence")
			}
			return nil
		},
	}
}

func readAssureRequest(path string) (assurance.Request, error) {
	var r assurance.Request
	f, err := os.Open(path)
	if err != nil {
		return r, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxAssureRequest+1))
	if err != nil {
		return r, err
	}
	if len(raw) > maxAssureRequest {
		return r, fmt.Errorf("the request is larger than 4 MiB")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return r, fmt.Errorf("%s: %w", path, err)
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return r, fmt.Errorf("%s: expected one JSON request", path)
	}
	return r, nil
}
