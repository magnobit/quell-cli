package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
)

func newSDKCmd() *cobra.Command {
	var corePath, expectedHash string
	cmd := &cobra.Command{
		Use:   "sdk",
		Short: "Forward the SDK protocol to an explicitly pinned local Quell core",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if !filepath.IsAbs(corePath) {
				return fmt.Errorf("--core must be an absolute path")
			}
			path, err := filepath.EvalSymlinks(corePath)
			if err != nil {
				return err
			}
			if err := checkSDKCore(path, expectedHash); err != nil {
				return err
			}
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt)
			defer stop()
			child := exec.CommandContext(ctx, path, "sdk")
			child.WaitDelay = 2 * time.Second
			child.Stdin, child.Stdout, child.Stderr = cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr()
			return child.Run()
		},
	}
	cmd.Flags().StringVar(&corePath, "core", "", "absolute path to the exact local core executable")
	cmd.Flags().StringVar(&expectedHash, "sha256", "", "lowercase SHA-256 of the core executable")
	return cmd
}

func checkSDKCore(path, expectedHash string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("--core must name a regular file")
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	digest := sha256.New()
	if _, err := io.Copy(digest, file); err != nil {
		return err
	}
	if hex.EncodeToString(digest.Sum(nil)) != expectedHash {
		return fmt.Errorf("--sha256 does not match the selected core executable")
	}
	return nil
}
