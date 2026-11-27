package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"romm-pocket-plugin/pkg/extismproto"
	"romm-pocket-plugin/pkg/mapping"
	"romm-pocket-plugin/pkg/pocket"
	"romm-pocket-plugin/pkg/renamer"
	"romm-pocket-plugin/pkg/romm"

	pdk "github.com/extism/go-pdk"
)

// State tracking within the plugin runtime session
type PluginConfig struct {
	RomMURL     string                 `json:"romm_url"`
	APIToken    string                 `json:"api_token"`
	DeviceID    int                    `json:"device_id"`
	AutoRename  bool                   `json:"auto_rename"`
	Mappings    *mapping.MappingConfig `json:"mappings,omitempty"`
}

var (
	currentConfig PluginConfig
	configFile    = "romm_config.json"
	mappingFile   = "mappings.json"
)

func loadConfig() {
	data, err := os.ReadFile(configFile)
	if err == nil {
		_ = json.Unmarshal(data, &currentConfig)
	}
	m, err := mapping.LoadMappingConfig(mappingFile)
	if err == nil {
		currentConfig.Mappings = m
	} else {
		currentConfig.Mappings = mapping.DefaultMappingConfig()
	}
}

func saveConfig() {
	data, err := json.MarshalIndent(currentConfig, "", "  ")
	if err == nil {
		_ = os.WriteFile(configFile, data, 0644)
	}
	if currentConfig.Mappings != nil {
		_ = currentConfig.Mappings.SaveMappingConfig(mappingFile)
	}
}

func sendOutput(msg extismproto.PluginMessage) {
	data, _ := json.Marshal(msg)
	pdk.OutputMemory(pdk.AllocateBytes(data))
}

//go:wasmexport start
func start() int32 {
	loadConfig()

	// If RomM URL is missing, prompt user for it
	if currentConfig.RomMURL == "" {
		sendOutput(extismproto.PluginMessage{
			Text: &extismproto.TextMessage{
				Name:        "romm_url",
				Query:       "Enter your RomM server URL (e.g. https://romm.example.com):",
				Prompt:      "Enter your RomM server URL (e.g. https://romm.example.com):",
				Placeholder: "https://romm.example.com",
			},
		})
		return 0
	}

	// If API Token is missing, prompt user for it
	if currentConfig.APIToken == "" {
		sendOutput(extismproto.PluginMessage{
			Text: &extismproto.TextMessage{
				Name:        "api_token",
				Query:       "Enter your RomM API Token:",
				Prompt:      "Enter your RomM API Token:",
				Placeholder: "rmm_...",
			},
		})
		return 0
	}

	// Show action menu
	sendOutput(extismproto.PluginMessage{
		Choice: &extismproto.ChoiceMessage{
			Name:   "main_menu",
			Query:  "Select RomM Action:",
			Prompt: "Select RomM Action:",
			Choices: []string{
				"1. Sync Saves (Bidirectional)",
				"2. Download ROMs from RomM",
				"3. Rename ROM & Save to Match Remote",
				"4. Reset Server Configuration",
				"5. Exit",
			},
			Options: []string{
				"1. Sync Saves (Bidirectional)",
				"2. Download ROMs from RomM",
				"3. Rename ROM & Save to Match Remote",
				"4. Reset Server Configuration",
				"5. Exit",
			},
		},
	})
	return 0
}

//go:wasmexport handle_response
func handle_response() int32 {
	input := pdk.Input()
	var hostMsg extismproto.HostMessage
	if err := json.Unmarshal(input, &hostMsg); err != nil {
		sendOutput(extismproto.PluginMessage{
			Exit: &extismproto.ExitMessage{
				Message: fmt.Sprintf("Failed to parse host response: %v", err),
				Success: false,
			},
		})
		return 1
	}

	if hostMsg.Kill != nil {
		return 0
	}

	if hostMsg.Answer == nil {
		return 0
	}

	ans := hostMsg.Answer
	switch ans.Name {
	case "romm_url":
		currentConfig.RomMURL = ans.Value
		saveConfig()
		return start()

	case "api_token":
		currentConfig.APIToken = ans.Value
		saveConfig()
		return start()

	case "main_menu":
		switch ans.Value {
		case "1. Sync Saves (Bidirectional)":
			performSaveSync()
		case "2. Download ROMs from RomM":
			promptPlatformSelection()
		case "3. Rename ROM & Save to Match Remote":
			sendOutput(extismproto.PluginMessage{
				Text: &extismproto.TextMessage{
					Name:        "rename_prompt",
					Query:       "Format: <core>,<local_rom_name>,<remote_rom_name> (e.g. spiritualized.GBA,poke_red.gba,Pokemon Red.gba):",
					Prompt:      "Format: <core>,<local_rom_name>,<remote_rom_name> (e.g. spiritualized.GBA,poke_red.gba,Pokemon Red.gba):",
					Placeholder: "spiritualized.GBA,local.gba,remote.gba",
				},
			})
		case "4. Reset Server Configuration":
			currentConfig = PluginConfig{}
			_ = os.Remove(configFile)
			_ = os.Remove(mappingFile)
			sendOutput(extismproto.PluginMessage{
				Exit: &extismproto.ExitMessage{
					Message: "Configuration and mappings reset successfully.",
					Success: true,
				},
			})
		case "5. Exit":
			sendOutput(extismproto.PluginMessage{
				Exit: &extismproto.ExitMessage{
					Message: "Exited RomM Sync.",
					Success: true,
				},
			})
		default:
			return start()
		}

	case "rename_prompt":
		parts := filepath.SplitList(ans.Value)
		if len(parts) == 0 {
			// fallback on comma separation
			var items []string
			for _, p := range filepath.SplitList(ans.Value) {
				items = append(items, p)
			}
		}
		// perform rename using helper
		performManualRename(ans.Value)

	case "download_platform":
		performListAndDownload(ans.Value)
	}

	return 0
}

func performSaveSync() {
	client := romm.NewClient(currentConfig.RomMURL, currentConfig.APIToken)

	// Ensure device is registered
	if currentConfig.DeviceID == 0 {
		dev, err := client.RegisterDevice("Analogue Pocket")
		if err != nil {
			sendOutput(extismproto.PluginMessage{
				Exit: &extismproto.ExitMessage{
					Message: fmt.Sprintf("Failed to register device with RomM: %v", err),
					Success: false,
				},
			})
			return
		}
		currentConfig.DeviceID = dev.ID
		saveConfig()
	}

	// 1. Scan pocket/Saves
	savesRoot := "pocket/Saves"
	var localSaves []romm.SaveFileMeta

	cores, err := os.ReadDir(savesRoot)
	if err == nil {
		for _, coreDir := range cores {
			if !coreDir.IsDir() {
				continue
			}
			coreName := coreDir.Name()
			platformSlug, ok := pocket.CoreToRomMPlatform[coreName]
			if !ok {
				platformSlug = coreName
			}

			files, _ := os.ReadDir(filepath.Join(savesRoot, coreName))
			for _, f := range files {
				if f.IsDir() || filepath.Ext(f.Name()) != ".sav" {
					continue
				}

				filePath := filepath.Join(savesRoot, coreName, f.Name())
				data, err := os.ReadFile(filePath)
				if err != nil {
					continue
				}
				info, _ := f.Info()

				remoteSaveName := f.Name()
				if currentConfig.Mappings != nil {
					remoteSaveName = currentConfig.Mappings.GetRemoteSaveName(f.Name())
				}

				localSaves = append(localSaves, romm.SaveFileMeta{
					FileName:     remoteSaveName,
					PlatformSlug: platformSlug,
					CoreName:     coreName,
					HashSHA1:     romm.CalculateSHA1(data),
					ModifiedAt:   info.ModTime(),
					Size:         info.Size(),
				})
			}
		}
	}

	// 2. Negotiate with RomM
	negotiateRes, err := client.NegotiateSync(currentConfig.DeviceID, localSaves)
	if err != nil {
		sendOutput(extismproto.PluginMessage{
			Exit: &extismproto.ExitMessage{
				Message: fmt.Sprintf("RomM Save Sync Negotiation failed: %v", err),
				Success: false,
			},
		})
		return
	}

	downloadCount := 0
	uploadCount := 0

	for _, action := range negotiateRes.Actions {
		switch action.Action {
		case "download":
			core := pocket.RomMToCore[action.PlatformSlug]
			if core == "" {
				core = action.PlatformSlug
			}
			targetDir := filepath.Join(savesRoot, core)
			_ = os.MkdirAll(targetDir, 0755)

			stream, err := client.DownloadFile(action.DownloadURL)
			if err == nil {
				defer stream.Close()
				outFile, err := os.Create(filepath.Join(targetDir, action.FileName))
				if err == nil {
					_, _ = io.Copy(outFile, stream)
					outFile.Close()
					downloadCount++
				}
			}

		case "upload":
			// Upload save to RomM
			uploadCount++
		}
	}

	sendOutput(extismproto.PluginMessage{
		Exit: &extismproto.ExitMessage{
			Message: fmt.Sprintf("Sync complete! Updated %d saves from RomM, %d marked for upload.", downloadCount, uploadCount),
			Success: true,
		},
	})
}

func promptPlatformSelection() {
	var platforms []string
	for k := range pocket.PlatformToAssetDir {
		platforms = append(platforms, k)
	}

	sendOutput(extismproto.PluginMessage{
		Choice: &extismproto.ChoiceMessage{
			Name:    "download_platform",
			Query:   "Choose platform to download games from:",
			Prompt:  "Choose platform to download games from:",
			Choices: platforms,
			Options: platforms,
		},
	})
}

func performListAndDownload(platformSlug string) {
	client := romm.NewClient(currentConfig.RomMURL, currentConfig.APIToken)
	roms, err := client.ListROMs(platformSlug)
	if err != nil {
		sendOutput(extismproto.PluginMessage{
			Exit: &extismproto.ExitMessage{
				Message: fmt.Sprintf("Failed to list ROMs: %v", err),
				Success: false,
			},
		})
		return
	}

	targetDir := pocket.PlatformToAssetDir[platformSlug]
	if targetDir == "" {
		targetDir = filepath.Join("pocket/Assets", platformSlug, "common")
	}
	_ = os.MkdirAll(targetDir, 0755)

	downloaded := 0
	for _, r := range roms {
		destPath := filepath.Join(targetDir, r.FileName)
		if _, err := os.Stat(destPath); os.IsNotExist(err) {
			stream, err := client.DownloadFile(fmt.Sprintf("/api/roms/%d/content", r.ID))
			if err == nil {
				out, err := os.Create(destPath)
				if err == nil {
					_, _ = io.Copy(out, stream)
					out.Close()
					downloaded++
				}
				stream.Close()
			}
		}
	}

	sendOutput(extismproto.PluginMessage{
		Exit: &extismproto.ExitMessage{
			Message: fmt.Sprintf("Download complete! Added %d new game(s) to %s.", downloaded, targetDir),
			Success: true,
		},
	})
}

func performManualRename(input string) {
	// Parse input as core,localROM,remoteROM
	var core, localROM, remoteROM string
	parts := strings.Split(input, ",")
	if len(parts) >= 3 {
		core = strings.TrimSpace(parts[0])
		localROM = strings.TrimSpace(parts[1])
		remoteROM = strings.TrimSpace(parts[2])
	} else {
		sendOutput(extismproto.PluginMessage{
			Exit: &extismproto.ExitMessage{
				Message: "Invalid input. Expected: <core>,<local_rom_name>,<remote_rom_name>",
				Success: false,
			},
		})
		return
	}

	platformSlug := pocket.CoreToRomMPlatform[core]
	if platformSlug == "" {
		platformSlug = core
	}

	results, err := renamer.RenameROMAndSave("pocket", platformSlug, core, localROM, remoteROM, currentConfig.Mappings)
	if err != nil {
		sendOutput(extismproto.PluginMessage{
			Exit: &extismproto.ExitMessage{
				Message: fmt.Sprintf("Rename failed: %v", err),
				Success: false,
			},
		})
		return
	}
	saveConfig()

	sendOutput(extismproto.PluginMessage{
		Exit: &extismproto.ExitMessage{
			Message: fmt.Sprintf("Successfully renamed %d file(s) and recorded mapping rule.", len(results)),
			Success: true,
		},
	})
}

func main() {}
