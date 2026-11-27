package mapping

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// MappingConfig stores custom user-defined mappings between Pocket cores, ROM names, and RomM platforms/games.
type MappingConfig struct {
	// CoreToPlatform maps an Analogue Pocket core directory name to a RomM platform slug.
	// Example: "spiritualized.GBA" -> "gba"
	CoreToPlatform map[string]string `json:"core_to_platform"`

	// GameRenames maps a local ROM base filename to a RomM canonical filename.
	// Example: "Pokemon - Fire Red Version (USA).gba" -> "Pokemon FireRed.gba"
	GameRenames map[string]string `json:"game_renames"`

	// SaveRenames maps a local save filename to RomM remote save filename.
	// Example: "Pokemon - Fire Red Version (USA).sav" -> "Pokemon FireRed.sav"
	SaveRenames map[string]string `json:"save_renames"`
}

// DefaultMappingConfig provides standard defaults for Analogue Pocket.
func DefaultMappingConfig() *MappingConfig {
	return &MappingConfig{
		CoreToPlatform: map[string]string{
			"spiritualized.GBA":     "gba",
			"spiritualized.GBC":     "gbc",
			"spiritualized.GB":      "gb",
			"spiritualized.GG":      "gamegear",
			"spiritualized.SMS":     "mastersystem",
			"spiritualized.Genesis": "megadrive",
			"agg23.snes":            "snes",
			"agg23.nes":             "nes",
			"Spiritualized.NeoGeo":  "neogeo",
			"Spiritualized.PCE":     "pce",
			"Spiritualized.NGPC":    "ngpc",
			"Spiritualized.WS":      "wonderswan",
			"Spiritualized.WSC":     "wonderswancolor",
			"joshcampbell191.lynx":  "lynx",
		},
		GameRenames: make(map[string]string),
		SaveRenames: make(map[string]string),
	}
}

// LoadMappingConfig loads mappings from disk, or returns defaults if the file does not exist.
func LoadMappingConfig(path string) (*MappingConfig, error) {
	cfg := DefaultMappingConfig()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, err
	}

	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// SaveMappingConfig writes the mapping config to disk.
func (m *MappingConfig) SaveMappingConfig(path string) error {
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		_ = os.MkdirAll(dir, 0755)
	}

	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// GetRemoteGameName returns the mapped remote name or the original name if no mapping exists.
func (m *MappingConfig) GetRemoteGameName(localName string) string {
	if remote, ok := m.GameRenames[localName]; ok && remote != "" {
		return remote
	}
	return localName
}

// GetRemoteSaveName returns the mapped remote save name or the original name if no mapping exists.
func (m *MappingConfig) GetRemoteSaveName(localSaveName string) string {
	if remote, ok := m.SaveRenames[localSaveName]; ok && remote != "" {
		return remote
	}

	// If no explicit save rename, check if the corresponding ROM has a rename
	baseName := strings.TrimSuffix(localSaveName, filepath.Ext(localSaveName))
	for localROM, remoteROM := range m.GameRenames {
		localROMBase := strings.TrimSuffix(localROM, filepath.Ext(localROM))
		if localROMBase == baseName {
			remoteROMBase := strings.TrimSuffix(remoteROM, filepath.Ext(remoteROM))
			return remoteROMBase + ".sav"
		}
	}

	return localSaveName
}

// AddMapping registers a mapping and optional automatic save renaming rule.
func (m *MappingConfig) AddMapping(localROM, remoteROM string) {
	m.GameRenames[localROM] = remoteROM

	localBase := strings.TrimSuffix(localROM, filepath.Ext(localROM))
	remoteBase := strings.TrimSuffix(remoteROM, filepath.Ext(remoteROM))
	m.SaveRenames[localBase+".sav"] = remoteBase + ".sav"
}
