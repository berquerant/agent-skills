package cache

import (
	"cmp"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type cacheFileRecord struct {
	relPath   string
	key       string
	createdTS int64
	ttlTS     int64
	version   int
	size      int64
}

func isShardDirName(name string) bool {
	if len(name) != 2 {
		return false
	}
	for i := range 2 {
		c := name[i]
		isAlphaNum := (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		if !isAlphaNum && c != '_' && c != '-' {
			return false
		}
	}
	return true
}

func listShardDirs(root *os.Root) []string {
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return nil
	}
	var shards []string
	for _, d := range entries {
		if d.IsDir() && isShardDirName(d.Name()) {
			shards = append(shards, d.Name())
		}
	}
	return shards
}

type shardZstEntry struct {
	relPath  string
	fileName string
	info     os.FileInfo
}

func forEachShardZstEntry(root *os.Root, shard string, visit func(shardZstEntry)) {
	entries, err := fs.ReadDir(root.FS(), shard)
	if err != nil {
		return
	}
	for _, d := range entries {
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".zst") {
			continue
		}
		info, statErr := d.Info()
		if statErr != nil {
			continue
		}
		visit(shardZstEntry{
			relPath:  filepath.Join(shard, d.Name()),
			fileName: d.Name(),
			info:     info,
		})
	}
}

func isTmpFile(name string) bool {
	return strings.HasPrefix(name, ".tmp_")
}

func isStaleTmpFile(info os.FileInfo, now int64, force bool) bool {
	return force || (now-info.ModTime().Unix() >= staleTmpAgeSec)
}

func (s *Storage) initScanTotalSize() {
	now := s.config.nowUnix()
	_ = s.withLockedRoot(func(root *os.Root) {
		var total int64
		for _, shard := range listShardDirs(root) {
			forEachShardZstEntry(root, shard, func(e shardZstEntry) {
				if isTmpFile(e.fileName) {
					if isStaleTmpFile(e.info, now, false) {
						_ = root.Remove(e.relPath)
					}
					return
				}
				total += e.info.Size()
			})
		}
		s.totalCompressedSize = total
	})
}

func parseCacheFileInfo(relPath, fileName string, size int64) (cacheFileRecord, bool) {
	if !strings.HasSuffix(fileName, ".zst") || isTmpFile(fileName) {
		return cacheFileRecord{}, false
	}
	stem := strings.TrimSuffix(fileName, ".zst")
	parsed, ok := parseStandardStem(stem)
	if !ok {
		return cacheFileRecord{}, false
	}
	return cacheFileRecord{
		relPath:   relPath,
		key:       parsed.key,
		createdTS: parsed.createdTS,
		ttlTS:     parsed.ttlTS,
		version:   parsed.version,
		size:      size,
	}, true
}

type parsedStandardStem struct {
	key       string
	createdTS int64
	ttlTS     int64
	version   int
}

func parseStandardStem(stem string) (parsedStandardStem, bool) {
	parts := rsplitN(stem, "_", 3)
	if len(parts) != 4 {
		return parsedStandardStem{}, false
	}
	k, cStr, tStr, vStr := parts[0], parts[1], parts[2], parts[3]
	if !isDigits(cStr) || !isDigits(tStr) || !isDigits(vStr) || !IsValidCacheKey(k) {
		return parsedStandardStem{}, false
	}
	c, err1 := strconv.ParseInt(cStr, 10, 64)
	t, err2 := strconv.ParseInt(tStr, 10, 64)
	v, err3 := strconv.Atoi(vStr)
	if err1 != nil || err2 != nil || err3 != nil || v <= 0 {
		return parsedStandardStem{}, false
	}
	return parsedStandardStem{
		key:       k,
		createdTS: c,
		ttlTS:     t,
		version:   v,
	}, true
}

func rsplitN(s, sep string, maxSplits int) []string {
	var rightParts []string
	rem := s
	for range maxSplits {
		idx := strings.LastIndex(rem, sep)
		if idx < 0 {
			break
		}
		rightParts = append(rightParts, rem[idx+len(sep):])
		rem = rem[:idx]
	}
	out := make([]string, 0, len(rightParts)+1)
	out = append(out, rem)
	for _, rightPart := range slices.Backward(rightParts) {
		out = append(out, rightPart)
	}
	return out
}

func (s *Storage) findFilesByKey(root *os.Root, baseKey string) []cacheFileRecord {
	shard := baseKey[:2]
	prefix := baseKey + "_"
	var records []cacheFileRecord
	forEachShardZstEntry(root, shard, func(e shardZstEntry) {
		if !strings.HasPrefix(e.fileName, prefix) {
			return
		}
		if rec, ok := parseCacheFileInfo(e.relPath, e.fileName, e.info.Size()); ok && rec.key == baseKey {
			records = append(records, rec)
		}
	})
	return records
}

type scannedCacheFiles struct {
	valid   []cacheFileRecord
	expired []cacheFileRecord
}

func (s *Storage) findAndCleanFiles(root *os.Root, baseKey string, now int64) scannedCacheFiles {
	files := s.findFilesByKey(root, baseKey)
	var out scannedCacheFiles
	for _, item := range files {
		if item.ttlTS <= now {
			s.unlinkAndDeduct(root, item.relPath, item.size)
			out.expired = append(out.expired, item)
		} else {
			out.valid = append(out.valid, item)
		}
	}
	return out
}

func findTargetFile(targetVer VersionTarget, scanned scannedCacheFiles) (*cacheFileRecord, string) {
	if targetVer.Kind == VersionNone || targetVer.Kind == VersionLatest {
		if len(scanned.valid) == 0 {
			return nil, "expired"
		}
		slices.SortFunc(scanned.valid, func(a, b cacheFileRecord) int {
			return cmp.Compare(b.version, a.version)
		})
		picked := scanned.valid[0]
		return &picked, ""
	}

	for i := range scanned.valid {
		if scanned.valid[i].version == targetVer.Number {
			return &scanned.valid[i], ""
		}
	}
	for i := range scanned.expired {
		if scanned.expired[i].version == targetVer.Number {
			return nil, "expired"
		}
	}
	return nil, "miss"
}
