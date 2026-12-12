package store

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// GenerateID returns a random 16-byte (32 hex chars) identifier.
func GenerateID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("read random bytes: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}

// WriteAtomic writes data to targetPath atomically by writing to a unique .tmp_<pid>_<id>
// file in the same directory, syncing, closing, and renaming over targetPath.
func WriteAtomic(targetPath string, data []byte, perm os.FileMode) error {
	return WriteAtomicRoot(filepath.Dir(targetPath), filepath.Base(targetPath), data, perm)
}

// WriteAtomicRoot writes data to relPath inside rootDir atomically using a single
// os.OpenRoot(rootDir) boundary for intermediate directory creation, temporary file
// creation, and atomic rename, preventing symlink traversal across all intermediate segments.
func WriteAtomicRoot(rootDir, relPath string, data []byte, perm os.FileMode) error {
	cleanRel := filepath.Clean(relPath)
	if cleanRel == "" || cleanRel == "." || filepath.IsAbs(cleanRel) {
		return fmt.Errorf("invalid relative path %q", relPath)
	}
	if err := os.MkdirAll(rootDir, 0o700); err != nil {
		return fmt.Errorf("create root dir: %w", err)
	}

	root, err := os.OpenRoot(rootDir)
	if err != nil {
		return fmt.Errorf("open root dir: %w", err)
	}
	defer func() { _ = root.Close() }()

	subDir := filepath.Dir(cleanRel)
	if subDir != "." && subDir != "" {
		if err := root.MkdirAll(subDir, 0o700); err != nil {
			return fmt.Errorf("create parent dir within root: %w", err)
		}
	}

	tmpRel, err := makeTempRelPath(subDir, filepath.Base(cleanRel))
	if err != nil {
		return err
	}
	if err := writeAndSyncTempFile(root, tmpRel, data, perm); err != nil {
		return err
	}
	if err := root.Rename(tmpRel, cleanRel); err != nil {
		_ = root.Remove(tmpRel)
		return fmt.Errorf("rename temp file to target: %w", err)
	}
	return nil
}

func makeTempRelPath(subDir, base string) (string, error) {
	id, err := GenerateID()
	if err != nil {
		return "", err
	}
	tmpBase := fmt.Sprintf(".tmp_%d_%s%s", os.Getpid(), id, filepath.Ext(base))
	if subDir != "." && subDir != "" {
		return filepath.Join(subDir, tmpBase), nil
	}
	return tmpBase, nil
}

func writeAndSyncTempFile(root *os.Root, tmpRel string, data []byte, perm os.FileMode) error {
	f, err := root.OpenFile(tmpRel, os.O_CREATE|os.O_EXCL|os.O_WRONLY, perm)
	if err != nil {
		return fmt.Errorf("open temp file: %w", err)
	}
	cleanup := func() {
		_ = f.Close()
		_ = root.Remove(tmpRel)
	}
	if _, err := f.Write(data); err != nil {
		cleanup()
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := f.Sync(); err != nil {
		cleanup()
		return fmt.Errorf("sync temp file: %w", err)
	}
	if err := f.Close(); err != nil {
		_ = root.Remove(tmpRel)
		return fmt.Errorf("close temp file: %w", err)
	}
	return nil
}

// CleanStaleTmpFiles removes any .tmp_* files under rootDir whose modification time
// is older than maxAge relative to now, using os.Root to prevent symlink TOCTOU traversal.
// It returns the number of removed files.
func CleanStaleTmpFiles(rootDir string, now time.Time, maxAge time.Duration) (int, error) {
	root, err := os.OpenRoot(rootDir)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	defer func() { _ = root.Close() }()

	removed := 0
	walkErr := fs.WalkDir(root.FS(), ".", func(relPath string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if d.IsDir() || !strings.HasPrefix(d.Name(), ".tmp_") {
			return nil
		}
		info, statErr := d.Info()
		if statErr != nil {
			return nil
		}
		if now.Sub(info.ModTime()) >= maxAge {
			if rmErr := root.Remove(relPath); rmErr == nil {
				removed++
			}
		}
		return nil
	})
	if os.IsNotExist(walkErr) {
		return removed, nil
	}
	return removed, walkErr
}
