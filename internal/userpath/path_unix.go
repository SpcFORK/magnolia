//go:build !windows

package userpath

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const pathStart = "# Magnolia PATH (managed)\n"
const pathEnd = "# End Magnolia PATH\n"

func installerProfileContents(old []byte, dir string) ([]byte, error) {
	if !filepath.IsAbs(dir) || strings.ContainsAny(dir, ":\x00\r\n") {
		return nil, errors.New("PATH directory must be absolute and contain no colon or line breaks")
	}
	if bytes.Count(old, []byte(pathStart)) > 1 || bytes.Count(old, []byte(pathEnd)) > 1 {
		return nil, errors.New("ambiguous Magnolia block in profile")
	}
	start, end := bytes.Index(old, []byte(pathStart)), bytes.Index(old, []byte(pathEnd))
	if (start < 0) != (end < 0) || (start >= 0 && (end < start || (start > 0 && old[start-1] != '\n') || (end > 0 && old[end-1] != '\n'))) {
		return nil, errors.New("malformed Magnolia block in profile")
	}
	quote := "'" + strings.ReplaceAll(dir, "'", "'\"'\"'") + "'"
	block := pathStart + "_magnolia_path=" + quote + "\ncase \":${PATH-}:\" in\n  *\":$_magnolia_path:\"*) ;;\n  *) PATH=\"${PATH:+$PATH:}$_magnolia_path\" ;;\nesac\nunset _magnolia_path\nexport PATH\n" + pathEnd
	if start >= 0 {
		after := end + len(pathEnd)
		result := make([]byte, 0, len(old)+len(block))
		result = append(result, old[:start]...)
		result = append(result, block...)
		result = append(result, old[after:]...)
		return result, nil
	}
	result := append([]byte(nil), old...)
	if len(result) > 0 && result[len(result)-1] != '\n' {
		result = append(result, '\n')
	}
	return append(result, block...), nil
}

// Add updates the current user's PATH after explicit user consent.
func Add(dir string) (bool, string, error) {
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return false, "", errors.New("cannot determine an absolute home directory")
	}
	return installerUpdateProfile(filepath.Join(home, ".profile"), dir)
}

// This checks for intervening edits, but the final rename cannot be a compare-
// and-swap against unrelated programs. Do not edit the profile concurrently.
func installerUpdateProfile(profile, dir string) (bool, string, error) {
	before, err := os.Lstat(profile)
	exists := err == nil
	if err != nil && !os.IsNotExist(err) {
		return false, "", err
	}
	var old []byte
	mode := os.FileMode(0600)
	if exists {
		if !before.Mode().IsRegular() || before.Size() > 1024*1024 {
			return false, "", errors.New("profile is not a regular file or exceeds 1 MiB")
		}
		mode = before.Mode().Perm()
		old, err = os.ReadFile(profile)
		if err != nil {
			return false, "", err
		}
		if len(old) > 1024*1024 {
			return false, "", errors.New("profile exceeds 1 MiB")
		}
	}
	next, err := installerProfileContents(old, dir)
	if err != nil {
		return false, "", err
	}
	if bytes.Equal(old, next) {
		return false, "", nil
	}
	f, err := os.CreateTemp(filepath.Dir(profile), ".magnolia-profile-*")
	if err != nil {
		return false, "", err
	}
	temp := f.Name()
	defer os.Remove(temp)
	if err = f.Chmod(mode); err == nil {
		_, err = f.Write(next)
	}
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return false, "", err
	}
	if !exists {
		if err = os.Link(temp, profile); err != nil {
			return false, "", fmt.Errorf("profile appeared or cannot be created: %w", err)
		}
	} else {
		now, statErr := os.Lstat(profile)
		if statErr != nil || !now.Mode().IsRegular() || !os.SameFile(before, now) || now.Size() != before.Size() || !now.ModTime().Equal(before.ModTime()) {
			return false, "", errors.New("profile changed while updating; retry")
		}
		current, readErr := os.ReadFile(profile)
		if readErr != nil || !bytes.Equal(current, old) {
			return false, "", errors.New("profile changed while updating; retry")
		}
		if err = os.Rename(temp, profile); err != nil {
			return false, "", err
		}
	}
	return true, "", nil
}
