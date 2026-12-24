package cache

import (
	"time"

	"github.com/berquerant/agent-skills/internal/feature"
)

// Config holds the configuration for the cache feature.
type Config struct {
	Dir string
	// MaxTTL is the maximum allowed cache TTL in seconds.
	MaxTTL int
	// MaxCacheSize is the maximum uncompressed cache entry size in bytes.
	MaxCacheSize int64
	// MaxTotalCompressedCacheSize is the maximum total compressed cache size on disk in bytes.
	MaxTotalCompressedCacheSize int64
	Clock                       feature.Clock
}

func (c Config) nowUnix() int64 {
	if c.Clock != nil {
		return c.Clock.Now().Unix()
	}
	return time.Now().Unix()
}

// CacheEntry represents an individual cached execution record.
type CacheEntry struct {
	Type             string   `json:"type"`
	Name             string   `json:"name"`
	Args             []string `json:"args"`
	Dir              string   `json:"dir"`
	CreatedTimestamp int64    `json:"created_timestamp"`
	TTL              int      `json:"ttl"`
	TTLTimestamp     int64    `json:"ttl_timestamp"`
	StartTimestamp   *int64   `json:"start_timestamp"`
	EndTimestamp     *int64   `json:"end_timestamp"`
	Description      *string  `json:"description"`
	Stdin            *string  `json:"stdin"`
	Stdout           string   `json:"stdout"`
	Stderr           string   `json:"stderr"`
	Success          bool     `json:"success"`
	StatusCode       *int     `json:"status_code"`
	StatusString     *string  `json:"status_string"`
}

// Normalize ensures non-nil Args slice before serialization.
func (e *CacheEntry) Normalize() {
	if e.Args == nil {
		e.Args = []string{}
	}
}

// VersionInfo represents metadata for an existing cache entry version.
type VersionInfo struct {
	Version          int    `json:"version"`
	Key              string `json:"key"`
	CreatedTimestamp int64  `json:"created_timestamp"`
	TTLTimestamp     int64  `json:"ttl_timestamp"`
	Expired          bool   `json:"expired"`
}

// StorageResult is returned by Storage.Set.
type StorageResult struct {
	Success bool
	Key     *string
	Version *int
	Message *string
}

// GetResult is returned by Storage.Get.
type GetResult struct {
	Hit     bool
	Key     string
	Version *int
	Data    *CacheEntry
	Reason  string
}

// DeleteResult is returned by Storage.Delete.
type DeleteResult struct {
	Hit          bool
	Deleted      bool
	Key          string
	Version      *int
	DeletedCount int
}

// VersionResult is returned by Storage.Version.
type VersionResult struct {
	Hit      bool
	Key      string
	Versions []VersionInfo
	Reason   string
}

// PurgeResult is returned by Storage.Purge.
type PurgeResult struct {
	Success      bool
	DeletedCount int
	FreedBytes   int64
	All          bool
	Message      *string
}

// GetOutput is the typed output struct for cache_get tool.
type GetOutput struct {
	Hit     bool        `json:"hit"`
	Key     string      `json:"key,omitempty"`
	Version *int        `json:"version,omitempty"`
	Data    *CacheEntry `json:"data,omitempty"`
	Reason  string      `json:"reason,omitempty"`
	Error   string      `json:"error,omitempty"`
	Message string      `json:"message,omitempty"`
}

// SetOutput is the typed output struct for cache_set tool.
type SetOutput struct {
	Success      bool    `json:"success"`
	Key          *string `json:"key,omitempty"`
	Version      *int    `json:"version,omitempty"`
	EffectiveTTL *int    `json:"effective_ttl,omitempty"`
	TTLClamped   bool    `json:"ttl_clamped,omitempty"`
	Message      *string `json:"message,omitempty"`
	Advisory     string  `json:"advisory,omitempty"`
}

// ExistOutput is the typed output struct for cache_exist tool.
type ExistOutput struct {
	Hit     bool   `json:"hit"`
	Key     string `json:"key,omitempty"`
	Reason  string `json:"reason,omitempty"`
	Error   string `json:"error,omitempty"`
	Message string `json:"message,omitempty"`
}

// DeleteOutput is the typed output struct for cache_delete tool.
type DeleteOutput struct {
	Hit          bool   `json:"hit"`
	Deleted      bool   `json:"deleted"`
	Key          string `json:"key,omitempty"`
	Version      *int   `json:"version,omitempty" jsonschema:"Target version number (integer >= 1, or omitted when all versions deleted)"`
	DeletedCount int    `json:"deleted_count"`
	Reason       string `json:"reason,omitempty"`
	Error        string `json:"error,omitempty"`
	Message      string `json:"message,omitempty"`
}

// VersionOutput is the typed output struct for cache_version tool.
type VersionOutput struct {
	Hit      bool          `json:"hit"`
	Key      string        `json:"key,omitempty"`
	Versions []VersionInfo `json:"versions"`
	Reason   string        `json:"reason,omitempty"`
	Error    string        `json:"error,omitempty"`
	Message  string        `json:"message,omitempty"`
}

// PurgeOutput is the typed output struct for cache_purge tool.
type PurgeOutput struct {
	Success      bool    `json:"success"`
	DeletedCount int     `json:"deleted_count"`
	FreedBytes   int64   `json:"freed_bytes"`
	All          bool    `json:"all"`
	Message      *string `json:"message,omitempty"`
}

// QueryInput holds parameters for get, exist, and delete operations.
type QueryInput struct {
	Key     string   `json:"key,omitempty" jsonschema:"Cache key (optionally including @<version>)"`
	Version *int     `json:"version,omitempty" jsonschema:"Target version number (integer >= 1)"`
	Type    string   `json:"type,omitempty" jsonschema:"Invocation type ('command', 'mcp', etc.)"`
	Name    string   `json:"name,omitempty" jsonschema:"Command or tool name"`
	Args    []string `json:"args,omitempty" jsonschema:"Ordered list of command or tool arguments"`
	Dir     string   `json:"dir,omitempty" jsonschema:"Working directory of the invocation"`
	Stdin   *string  `json:"stdin,omitempty" jsonschema:"Standard input string if provided"`
}

func (in QueryInput) toKeyInput() KeyInput {
	return KeyInput{
		ExplicitKey: in.Key,
		Type:        in.Type,
		Name:        in.Name,
		Dir:         in.Dir,
		Args:        in.Args,
		Stdin:       in.Stdin,
	}
}

// VersionInput holds parameters for the version operation.
type VersionInput struct {
	Key   string   `json:"key,omitempty" jsonschema:"Cache key (optionally including @<version>)"`
	Type  string   `json:"type,omitempty" jsonschema:"Invocation type ('command', 'mcp', etc.)"`
	Name  string   `json:"name,omitempty" jsonschema:"Command or tool name"`
	Args  []string `json:"args,omitempty" jsonschema:"Ordered list of command or tool arguments"`
	Dir   string   `json:"dir,omitempty" jsonschema:"Working directory of the invocation"`
	Stdin *string  `json:"stdin,omitempty" jsonschema:"Standard input string if provided"`
}

func (in VersionInput) toKeyInput() KeyInput {
	return KeyInput{
		ExplicitKey: in.Key,
		Type:        in.Type,
		Name:        in.Name,
		Dir:         in.Dir,
		Args:        in.Args,
		Stdin:       in.Stdin,
	}
}

// SetInput holds parameters for the set operation.
type SetInput struct {
	Type           string   `json:"type" jsonschema:"Invocation type ('command', 'mcp', etc.)"`
	Name           string   `json:"name" jsonschema:"Command or tool name"`
	Dir            string   `json:"dir" jsonschema:"Working directory of the invocation"`
	TTL            int      `json:"ttl" jsonschema:"Requested TTL in seconds (clamped to max_ttl)"`
	Stdout         string   `json:"stdout" jsonschema:"Standard output content"`
	Stderr         string   `json:"stderr" jsonschema:"Standard error content"`
	Success        bool     `json:"success" jsonschema:"Whether the invocation succeeded"`
	StartTimestamp *int64   `json:"start_timestamp,omitempty" jsonschema:"Optional start unix timestamp"`
	EndTimestamp   *int64   `json:"end_timestamp,omitempty" jsonschema:"Optional end unix timestamp"`
	Args           []string `json:"args,omitempty" jsonschema:"Ordered list of command or tool arguments"`
	Description    *string  `json:"description,omitempty" jsonschema:"Optional human-readable description"`
	Stdin          *string  `json:"stdin,omitempty" jsonschema:"Optional standard input"`
	StatusCode     *int     `json:"status_code,omitempty" jsonschema:"Optional process exit status code"`
	StatusString   *string  `json:"status_string,omitempty" jsonschema:"Optional status string"`
	Key            string   `json:"key,omitempty" jsonschema:"Optional explicit cache key"`
}

// PurgeInput holds parameters for the purge operation.
type PurgeInput struct {
	All bool `json:"all,omitempty" jsonschema:"When true, purges all cache files; when false, purges only expired files"`
}
