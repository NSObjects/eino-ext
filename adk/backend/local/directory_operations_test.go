/*
 * Copyright 2026 CloudWeGo Authors
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package local

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/cloudwego/eino/adk/filesystem"
	"github.com/stretchr/testify/require"
)

func TestFileOperationsRejectDirectories(t *testing.T) {
	ctx := context.Background()
	s, err := NewBackend(ctx, &Config{})
	require.NoError(t, err)
	root := t.TempDir()
	for _, name := range []string{"plain", "image.png", "document.pdf"} {
		path := filepath.Join(root, name)
		require.NoError(t, os.Mkdir(path, 0755))
		t.Run(name, func(t *testing.T) {
			_, err := s.Read(ctx, &filesystem.ReadRequest{FilePath: path})
			require.ErrorContains(t, err, "path is a directory, not a file")
			require.ErrorContains(t, s.Write(ctx, &filesystem.WriteRequest{FilePath: path, Content: "data"}), "path is a directory, not a file")
			require.ErrorContains(t, s.Edit(ctx, &filesystem.EditRequest{FilePath: path, OldString: "old", NewString: "new"}), "path is a directory, not a file")
			_, err = s.MultiModalRead(ctx, &filesystem.MultiModalReadRequest{ReadRequest: filesystem.ReadRequest{FilePath: path}})
			require.ErrorContains(t, err, "path is a directory, not a file")
			info, err := os.Stat(path)
			require.NoError(t, err)
			require.True(t, info.IsDir())
		})
	}
}

func TestFileOperationsDirectorySymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("creating symlinks on windows requires privileges")
	}
	ctx := context.Background()
	s, err := NewBackend(ctx, &Config{})
	require.NoError(t, err)
	root := t.TempDir()
	target := filepath.Join(root, "target")
	require.NoError(t, os.Mkdir(target, 0755))
	link := filepath.Join(root, "link")
	require.NoError(t, os.Symlink(target, link))
	_, err = s.Read(ctx, &filesystem.ReadRequest{FilePath: link})
	require.ErrorContains(t, err, "path is a directory, not a file")
	require.ErrorContains(t, s.Write(ctx, &filesystem.WriteRequest{FilePath: link, Content: "data"}), "path is a directory, not a file")
	require.ErrorContains(t, s.Edit(ctx, &filesystem.EditRequest{FilePath: link, OldString: "old", NewString: "new"}), "path is a directory, not a file")
	info, err := os.Lstat(link)
	require.NoError(t, err)
	require.NotZero(t, info.Mode()&os.ModeSymlink)
}

func TestFileOperationsRegularFileCompatibility(t *testing.T) {
	ctx := context.Background()
	s, err := NewBackend(ctx, &Config{})
	require.NoError(t, err)
	path := filepath.Join(t.TempDir(), "new-parent", "file.txt")
	require.NoError(t, s.Write(ctx, &filesystem.WriteRequest{FilePath: path, Content: ""}))
	msg, err := s.Read(ctx, &filesystem.ReadRequest{FilePath: path})
	require.NoError(t, err)
	require.Empty(t, msg.Content)
	require.NoError(t, s.Write(ctx, &filesystem.WriteRequest{FilePath: path, Content: "old"}))
	require.NoError(t, s.Edit(ctx, &filesystem.EditRequest{FilePath: path, OldString: "old", NewString: "new"}))
	msg, err = s.Read(ctx, &filesystem.ReadRequest{FilePath: path})
	require.NoError(t, err)
	require.Equal(t, "new", msg.Content)
}
