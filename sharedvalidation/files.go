// Package sharedvalidation provides common validation functions for filesystem operations.
package sharedvalidation

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/TubarrApp/gocommon/sharedconsts"
	"github.com/TubarrApp/gocommon/sharedtemplates"
)

// ValidateDirectory validates that the directory exists, else creates it if desired.
func ValidateDirectory(dir string, createIfNotFound bool, templateMap map[string]struct{}) (hasTemplating bool, fileInfo os.FileInfo, err error) {
	if strings.TrimSpace(dir) == "" {
		return false, nil, errors.New("directory is empty")
	}
	dir = filepath.Clean(dir)

	// Check template tags.
	if hasTemplating, errOrNil := checkTemplateTags(dir, templateMap); hasTemplating {
		return hasTemplating, nil, errOrNil // Do not stat templated directories, condition normal if tags are valid.
	}

	// Stat path.
	info, err := os.Stat(dir)
	if err == nil { // Err IS nil.
		if !info.IsDir() {
			return false, nil, fmt.Errorf("path %q is a file, not a directory", dir)
		}
		return false, info, nil
	}

	// Error other than non-existence.
	if !errors.Is(err, os.ErrNotExist) {
		return false, nil, fmt.Errorf("failed to stat directory %q: %w", dir, err)
	}

	// Does not exist, should not create.
	if !createIfNotFound {
		return false, nil, fmt.Errorf("directory %q does not exist", dir)
	}

	// Generate new directories.
	if err := os.MkdirAll(dir, sharedconsts.PermsGenericDir); err != nil {
		return false, nil, fmt.Errorf("directory %q does not exist and failed to create: %w", dir, err)
	}

	// Stat newly generated directory.
	info, err = os.Stat(dir)
	if err != nil {
		return false, nil, fmt.Errorf("failed to stat %q", dir)
	}
	return false, info, nil
}

// ValidateFile validates that the file exists, else creates it if desired.
func ValidateFile(path string, createIfNotFound bool, templateMap map[string]struct{}) (hasTemplating bool, fileInfo os.FileInfo, err error) {
	if strings.TrimSpace(path) == "" {
		return false, nil, errors.New("file path is empty")
	}
	path = filepath.Clean(path)

	// Check template tags.
	if hasTemplating, errOrNil := checkTemplateTags(path, templateMap); hasTemplating {
		return hasTemplating, nil, errOrNil // Do not stat templated directories, condition normal if tags are valid.
	}

	// Stat path.
	info, err := os.Stat(path)
	if err == nil { // Err IS nil.
		if info.IsDir() {
			return false, nil, fmt.Errorf("path %q is a directory, not a file", path)
		}
		return false, info, nil
	}

	// Error other than non-existence.
	if !errors.Is(err, os.ErrNotExist) {
		return false, nil, fmt.Errorf("failed to stat file %q: %w", path, err)
	}

	// Does not exist, should not create.
	if !createIfNotFound {
		return false, nil, fmt.Errorf("file %q does not exist", path)
	}

	// Generate new file (must close after os.Create()).
	file, err := os.Create(path)
	if err != nil {
		return false, nil, fmt.Errorf("file %q does not exist and failed to create: %w", path, err)
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil {
			fmt.Fprintf(os.Stderr, "Failed to close file %q: %v", file.Name(), closeErr)
		}
	}()

	// Return info and nil/err.
	fileInfo, err = os.Stat(path)
	return false, fileInfo, err
}

// IsHTTPURL reports whether s is an absolute http(s) URL with a host.
func IsHTTPURL(s string) bool {
	u, err := url.Parse(s)
	if err != nil || u == nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// ValidateThumbnail checks a thumbnail is an http(s) URL or an existing file.
func ValidateThumbnail(t string) error {
	if IsHTTPURL(t) {
		return nil
	}
	info, err := os.Stat(t)
	if err != nil {
		return fmt.Errorf("%q is neither an http(s) URL nor a readable file: %w", t, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%q is not a file", t)
	}
	return nil
}

// GetRenameFlag maps aliases from input if needed.
func GetRenameFlag(f string) (validRenameFlag string) {
	if f == "" {
		return ""
	}

	// Normalize string.
	f = strings.ReplaceAll(f, " ", "")
	f = strings.ToLower(f)

	if mapped, ok := sharedconsts.RenameAlias[f]; ok {
		f = mapped
	}

	// Check map.
	if _, ok := sharedconsts.ValidRenameFlags[f]; ok {
		return f
	}

	// No alias, send back zero.
	return ""
}

// **** Private **********************************************************************************

// checkTemplateTags checks if the input string contains template elements.
func checkTemplateTags(s string, templateMap map[string]struct{}) (hasTemplating bool, err error) {
	if strings.Contains(s, sharedtemplates.OpenTag) && strings.Contains(s, sharedtemplates.CloseTag) {

		// Check all template tags for validity.
		allValid := checkAllTemplateTags(s, templateMap)
		if !allValid {
			return true, fmt.Errorf("path %q contains unsupported template tags. Supported tags: %v", s, sharedtemplates.DescribeTags(templateMap))
		}
		return true, nil
	}
	return false, nil
}

// checkAllTemplateTags reports whether every template tag in s is in templateMap, with no stray delimiters.
func checkAllTemplateTags(s string, templateMap map[string]struct{}) bool {
	parts, stray := sharedtemplates.Split(s)
	if stray {
		return false
	}
	for _, p := range parts {
		if p.IsTag && !sharedtemplates.ValidTag(p.Text, templateMap) {
			return false
		}
	}
	return true
}
