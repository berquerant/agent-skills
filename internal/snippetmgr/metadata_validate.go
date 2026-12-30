package snippetmgr

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// Payload and query size limits protect memory, I/O, and evaluation latency.
const (
	// MaxCodeBytes caps saved snippet source code at 8 KiB, assuming small, focused CLI wrappers.
	MaxCodeBytes = 8 * 1024
	// MaxSnippetNameBytes caps snippet name length in bytes (ASCII-only).
	MaxSnippetNameBytes = 80
	// MaxNameBytes caps argument identifier length in bytes.
	MaxNameBytes = 128
	// MaxToolBytes caps each binary/tool name in Tools.
	MaxToolBytes = 64
	// MaxTagKeyBytes caps each Tag.Key length.
	MaxTagKeyBytes = 64
	// MaxTagValueBytes caps each Tag.Value length.
	MaxTagValueBytes = 256
	// MaxTextFieldBytes caps free-text metadata fields (Purpose, Output, ArgSpec.Description).
	MaxTextFieldBytes = 1024
	// MaxArrayItems caps slice lengths (Tools, Args, Tags, Categories) to prevent metadata bloat.
	MaxArrayItems = 32
	// MaxMetadataBytes caps the serialized discovery metadata JSON size.
	MaxMetadataBytes = 8 * 1024
	// MaxFilterBytes caps the length of expr-lang filter expressions in snippet_list.
	MaxFilterBytes = 1024
	// MaxInlineCommandBytes caps inline command strings accepted by snippet_check_inline (64 KiB).
	MaxInlineCommandBytes = 64 * 1024
	// DefaultListLimit is the default maximum number of snippet entries returned when ListInput.Limit is <= 0.
	DefaultListLimit = 10
	// MaxListLimit is the upper bound (in snippet entries) enforced on ListInput.Limit.
	MaxListLimit = 50
)

// safeIdentPattern restricts stored identifiers to [a-zA-Z0-9_:/-] so names and filter values remain predictable.
var safeIdentPattern = regexp.MustCompile(`^[a-zA-Z0-9_:/-]+$`)

func validateSafeIdent(field, val string, maxBytes int) error {
	if val == "" {
		return fmt.Errorf("%s must not be empty", field)
	}
	if len(val) > maxBytes {
		return fmt.Errorf("%s exceeds max length %d bytes", field, maxBytes)
	}
	if !safeIdentPattern.MatchString(val) {
		return fmt.Errorf("%s %q contains disallowed characters (allowed: [a-zA-Z0-9_:/-])", field, val)
	}
	return nil
}

func validateAccessMode(mode AccessMode) error {
	switch mode {
	case "", AccessModeReadOnly, AccessModeWrite, AccessModeDestructive:
		return nil
	default:
		return fmt.Errorf("invalid access_mode %q (allowed: readonly, write, destructive)", mode)
	}
}

func validateCategories(cats []Category) error {
	if len(cats) > MaxArrayItems {
		return fmt.Errorf("categories exceeds max count %d", MaxArrayItems)
	}
	for i, cat := range cats {
		switch cat {
		case CategoryVCS, CategoryCI, CategoryContainer, CategoryCloud, CategoryFS,
			CategoryBuild, CategoryPkg, CategoryNet, CategorySys, CategoryText, CategoryOther:
		default:
			return fmt.Errorf("categories[%d] invalid category %q (allowed: vcs, ci, container, cloud, fs, build, pkg, net, sys, text, other)", i, cat)
		}
	}
	return nil
}

func validateCreateMetadata(in CreateInput) error {
	if len(in.Code) > MaxCodeBytes {
		return fmt.Errorf("code exceeds max size %d bytes", MaxCodeBytes)
	}
	if err := validateAccessMode(in.AccessMode); err != nil {
		return err
	}
	if err := validateCategories(in.Categories); err != nil {
		return err
	}
	if len(in.Purpose) > MaxTextFieldBytes {
		return fmt.Errorf("purpose exceeds max length %d bytes", MaxTextFieldBytes)
	}
	if len(in.Output) > MaxTextFieldBytes {
		return fmt.Errorf("output exceeds max length %d bytes", MaxTextFieldBytes)
	}

	if err := validateTools(in.Tools); err != nil {
		return err
	}
	if err := validateArgs(in.Args); err != nil {
		return err
	}
	if err := validateTags(in.Tags); err != nil {
		return err
	}

	return checkDiscoveryMetadataSize(
		strings.TrimSpace(in.Purpose),
		in.Tools,
		in.AccessMode,
		in.Categories,
		in.Args,
		strings.TrimSpace(in.Output),
		in.Tags,
	)
}

func checkDiscoveryMetadataSize(
	purpose string,
	tools []string,
	accessMode AccessMode,
	categories []Category,
	args []ArgSpec,
	output string,
	tags []Tag,
) error {
	metaPayload, err := json.Marshal(struct {
		Purpose    string     `json:"purpose,omitempty"`
		Tools      []string   `json:"tools,omitempty"`
		AccessMode AccessMode `json:"access_mode,omitempty"`
		Categories []Category `json:"categories,omitempty"`
		Args       []ArgSpec  `json:"args,omitempty"`
		Output     string     `json:"output,omitempty"`
		Tags       []Tag      `json:"tags,omitempty"`
	}{
		Purpose:    purpose,
		Tools:      tools,
		AccessMode: accessMode,
		Categories: categories,
		Args:       args,
		Output:     output,
		Tags:       tags,
	})
	if err != nil {
		return fmt.Errorf("marshal metadata for size check: %w", err)
	}
	if len(metaPayload) > MaxMetadataBytes {
		return fmt.Errorf("metadata exceeds max size %d bytes", MaxMetadataBytes)
	}
	return nil
}

func validateTools(tools []string) error {
	if len(tools) > MaxArrayItems {
		return fmt.Errorf("tools exceeds max count %d", MaxArrayItems)
	}
	for i, t := range tools {
		if err := validateSafeIdent(fmt.Sprintf("tools[%d]", i), t, MaxToolBytes); err != nil {
			return err
		}
	}
	return nil
}

func validateArgs(args []ArgSpec) error {
	if len(args) > MaxArrayItems {
		return fmt.Errorf("args exceeds max count %d", MaxArrayItems)
	}
	for i, a := range args {
		if err := validateSafeIdent(fmt.Sprintf("args[%d].name", i), a.Name, MaxNameBytes); err != nil {
			return err
		}
		if len(a.Description) > MaxTextFieldBytes {
			return fmt.Errorf("args[%d].description exceeds max length %d bytes", i, MaxTextFieldBytes)
		}
	}
	return nil
}

func validateTags(tags []Tag) error {
	if len(tags) > MaxArrayItems {
		return fmt.Errorf("tags exceeds max count %d", MaxArrayItems)
	}
	for i, tag := range tags {
		if err := validateSafeIdent(fmt.Sprintf("tags[%d].key", i), tag.Key, MaxTagKeyBytes); err != nil {
			return err
		}
		if err := validateSafeIdent(fmt.Sprintf("tags[%d].value", i), tag.Value, MaxTagValueBytes); err != nil {
			return err
		}
	}
	return nil
}
