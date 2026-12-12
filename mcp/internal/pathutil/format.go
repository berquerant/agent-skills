package pathutil

import (
	"fmt"
	"path/filepath"
)

// FormatMarkdownLink formats an absolute file path according to the output-presentation convention:
// [<basename>](file://<abs_path>).
func FormatMarkdownLink(absPath string) string {
	slashPath := filepath.ToSlash(absPath)
	base := filepath.Base(slashPath)
	return fmt.Sprintf("[%s](file://%s)", base, slashPath)
}
