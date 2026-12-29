/*
Copyright 2016 Google LLC

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    https://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Package file provides utility file operations.
package file

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"

	"github.com/bazel-contrib/buildtools/v10/wspace"
)

// ReadFile can be updated from the caller to change the API
// for reading a file.
var ReadFile = readFile

// WriteFile can be updated from the caller to change the API
// for writing a file.
var WriteFile = writeFile

// WriteFileMode can be updated from the caller to change the API
// for writing a file with a specific mode.
var WriteFileMode = writeFileMode

// OpenReadFile can be updated from the caller to change the API
// for opening a file.
var OpenReadFile = openReadFile

// DisableSymlinkSafety disables symlink safety checks for WriteFile and WriteFileMode.
var DisableSymlinkSafety bool

// readFile is like os.ReadFile.
func readFile(name string) ([]byte, os.FileInfo, error) {
	fi, err := os.Stat(name)
	if err != nil {
		return nil, nil, err
	}

	data, err := os.ReadFile(name)
	return data, fi, err
}

// writeFile is like os.WriteFile.
func writeFile(name string, data []byte) error {
	return WriteFileMode(name, data, 0644)
}

// WriteFileSafe writes data to name with mode 0644 while enforcing symlink
// safety checks regardless of DisableSymlinkSafety. Symlink safety is enforced
// only on Linux; on other platforms the write uses os.WriteFile and follows
// symlinks.
func WriteFileSafe(name string, data []byte) error {
	return writeFileModeWithSafety(name, data, 0644, false)
}

// writeFileMode is like os.WriteFile with a mode, honoring DisableSymlinkSafety.
func writeFileMode(name string, data []byte, mode os.FileMode) error {
	return writeFileModeWithSafety(name, data, mode, DisableSymlinkSafety)
}

func writeFileModeWithSafety(name string, data []byte, mode os.FileMode, disableSymlinkSafety bool) error {
	// The Linux-only check is a holdover from the previous safeopen implementation
	// and can be removed later since writeFileBeneath now uses os.OpenRoot.
	if disableSymlinkSafety || runtime.GOOS != "linux" {
		return os.WriteFile(name, data, mode)
	}
	// If we are in a workspace, we allow writes to any symlinked file within the workspace.
	if wsRoot, _ := wspace.FindWorkspaceRoot(name); wsRoot != "" {
		relPath, err := filepath.Rel(wsRoot, name)
		if err != nil {
			return err
		}
		return writeFileBeneath(wsRoot, relPath, data, mode)
	}
	dir, file := filepath.Split(name)
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	// If we are not in a workspace, we only allow writes to the directory where the file is located.
	return writeFileBeneath(absDir, file, data, mode)
}

func writeFileBeneath(dir, name string, data []byte, mode os.FileMode) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()

	f, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// openReadFile is like os.Open.
func openReadFile(name string) io.ReadCloser {
	f, err := os.Open(name)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Could not open %s\n", name)
		os.Exit(1)
	}
	return f
}
