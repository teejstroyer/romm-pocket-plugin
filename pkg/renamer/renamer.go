package renamer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"romm-pocket-plugin/pkg/mapping"
)

// RenameResult records actions taken during a rename operation.
type RenameResult struct {
	OriginalPath string
	NewPath      string
	Type         string // "ROM" or "SAVE"
	Error        error
}

// RenameROMAndSave renames a local ROM file and its associated .sav file to match the remote canonical name.
func RenameROMAndSave(pocketRoot, platformSlug, coreName, localROMName, remoteROMName string, mappings *mapping.MappingConfig) ([]RenameResult, error) {
	var results []RenameResult

	if localROMName == remoteROMName {
		return results, nil
	}

	// 1. Rename ROM in pocket/Assets/<platform>/common/ or pocket/Assets/<platform>/
	assetDirCandidates := []string{
		filepath.Join(pocketRoot, "Assets", platformSlug, "common"),
		filepath.Join(pocketRoot, "Assets", platformSlug),
		filepath.Join(pocketRoot, "Assets", platformSlug, coreName),
	}

	for _, dir := range assetDirCandidates {
		srcPath := filepath.Join(dir, localROMName)
		if _, err := os.Stat(srcPath); err == nil {
			destPath := filepath.Join(dir, remoteROMName)
			err := os.Rename(srcPath, destPath)
			results = append(results, RenameResult{
				OriginalPath: srcPath,
				NewPath:      destPath,
				Type:         "ROM",
				Error:        err,
			})
			break
		}
	}

	// 2. Rename Save in pocket/Saves/<coreName>/
	localBase := strings.TrimSuffix(localROMName, filepath.Ext(localROMName))
	remoteBase := strings.TrimSuffix(remoteROMName, filepath.Ext(remoteROMName))

	localSaveName := localBase + ".sav"
	remoteSaveName := remoteBase + ".sav"

	saveDir := filepath.Join(pocketRoot, "Saves", coreName)
	srcSavePath := filepath.Join(saveDir, localSaveName)

	if _, err := os.Stat(srcSavePath); err == nil {
		destSavePath := filepath.Join(saveDir, remoteSaveName)
		err := os.Rename(srcSavePath, destSavePath)
		results = append(results, RenameResult{
			OriginalPath: srcSavePath,
			NewPath:      destSavePath,
			Type:         "SAVE",
			Error:        err,
		})
	}

	// 3. Update persistent mapping
	if mappings != nil {
		mappings.AddMapping(localROMName, remoteROMName)
	}

	return results, nil
}

// RenameSaveOnly renames a save file to match remote save naming convention.
func RenameSaveOnly(pocketRoot, coreName, localSaveName, remoteSaveName string) error {
	saveDir := filepath.Join(pocketRoot, "Saves", coreName)
	src := filepath.Join(saveDir, localSaveName)
	dest := filepath.Join(saveDir, remoteSaveName)

	if _, err := os.Stat(src); os.IsNotExist(err) {
		return fmt.Errorf("source save not found: %s", src)
	}
	return os.Rename(src, dest)
}
