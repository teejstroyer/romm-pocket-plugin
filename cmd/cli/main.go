package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"romm-pocket-plugin/pkg/mapping"
	"romm-pocket-plugin/pkg/pocket"
	"romm-pocket-plugin/pkg/renamer"
	"romm-pocket-plugin/pkg/romm"
)

var mappingFilePath = "mappings.json"

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("=== RomM <-> Analogue Pocket Sync Utility ===")
	fmt.Print("RomM Server URL (e.g. http://localhost:8080): ")
	rommURL, _ := reader.ReadString('\n')
	rommURL = strings.TrimSpace(rommURL)

	fmt.Print("RomM API Token: ")
	apiToken, _ := reader.ReadString('\n')
	apiToken = strings.TrimSpace(apiToken)

	fmt.Print("Path to Pocket SD root (e.g. /Volumes/POCKET or ./pocket): ")
	pocketRoot, _ := reader.ReadString('\n')
	pocketRoot = strings.TrimSpace(pocketRoot)

	// Load local mappings
	mappings, err := mapping.LoadMappingConfig(mappingFilePath)
	if err != nil {
		mappings = mapping.DefaultMappingConfig()
	}

	client := romm.NewClient(rommURL, apiToken)

	fmt.Println("\nRegistering device with RomM...")
	dev, err := client.RegisterDevice("Analogue Pocket CLI")
	if err != nil {
		fmt.Printf("Warning: Failed to register device: %v\nProceeding with device ID 1...\n", err)
	} else {
		fmt.Printf("Device registered successfully! ID: %d, UUID: %s\n", dev.ID, dev.UUID)
	}

	deviceID := 1
	if dev != nil {
		deviceID = dev.ID
	}

	for {
		fmt.Println("\nActions:")
		fmt.Println("1. Sync Saves")
		fmt.Println("2. Download Games by Platform")
		fmt.Println("3. Rename Local ROM & Save to Match RomM Remote")
		fmt.Println("4. View Active Mappings")
		fmt.Println("5. Exit")
		fmt.Print("Select an option (1-5): ")

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			syncSaves(client, deviceID, pocketRoot, mappings)
		case "2":
			downloadGames(client, reader, pocketRoot)
		case "3":
			renameGame(reader, pocketRoot, mappings)
		case "4":
			viewMappings(mappings)
		case "5":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}

func syncSaves(client *romm.Client, deviceID int, pocketRoot string, mappings *mapping.MappingConfig) {
	savesDir := filepath.Join(pocketRoot, "Saves")
	fmt.Printf("Scanning saves in %s...\n", savesDir)

	var localSaves []romm.SaveFileMeta
	entries, err := os.ReadDir(savesDir)
	if err != nil {
		fmt.Printf("Could not open saves directory: %v\n", err)
		return
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		coreName := entry.Name()
		platformSlug, ok := pocket.CoreToRomMPlatform[coreName]
		if !ok {
			platformSlug = coreName
		}

		coreDir := filepath.Join(savesDir, coreName)
		files, _ := os.ReadDir(coreDir)
		for _, f := range files {
			if f.IsDir() || filepath.Ext(f.Name()) != ".sav" {
				continue
			}
			fPath := filepath.Join(coreDir, f.Name())
			data, err := os.ReadFile(fPath)
			if err != nil {
				continue
			}
			info, _ := f.Info()

			remoteName := f.Name()
			if mappings != nil {
				remoteName = mappings.GetRemoteSaveName(f.Name())
			}

			localSaves = append(localSaves, romm.SaveFileMeta{
				FileName:     remoteName,
				PlatformSlug: platformSlug,
				CoreName:     coreName,
				HashSHA1:     romm.CalculateSHA1(data),
				ModifiedAt:   info.ModTime(),
				Size:         info.Size(),
			})
		}
	}

	fmt.Printf("Found %d local save(s). Negotiating with RomM...\n", len(localSaves))
	res, err := client.NegotiateSync(deviceID, localSaves)
	if err != nil {
		fmt.Printf("Negotiation failed: %v\n", err)
		return
	}

	for _, act := range res.Actions {
		fmt.Printf("Action for %s (%s): %s\n", act.FileName, act.PlatformSlug, act.Action)
		if act.Action == "download" {
			core := pocket.RomMToCore[act.PlatformSlug]
			if core == "" {
				core = act.PlatformSlug
			}
			destDir := filepath.Join(savesDir, core)
			_ = os.MkdirAll(destDir, 0755)

			stream, err := client.DownloadFile(act.DownloadURL)
			if err != nil {
				fmt.Printf("Failed to download %s: %v\n", act.FileName, err)
				continue
			}
			outFile, err := os.Create(filepath.Join(destDir, act.FileName))
			if err != nil {
				stream.Close()
				fmt.Printf("Failed to write %s: %v\n", act.FileName, err)
				continue
			}
			_, _ = outFile.ReadFrom(stream)
			outFile.Close()
			stream.Close()
			fmt.Printf("  -> Downloaded %s successfully!\n", act.FileName)
		}
	}
	fmt.Println("Save synchronization finished.")
}

func downloadGames(client *romm.Client, reader *bufio.Reader, pocketRoot string) {
	fmt.Print("Enter RomM platform slug (e.g. gba, gbc, snes, genesis): ")
	platform, _ := reader.ReadString('\n')
	platform = strings.TrimSpace(platform)

	roms, err := client.ListROMs(platform)
	if err != nil {
		fmt.Printf("Failed to fetch ROMs: %v\n", err)
		return
	}

	fmt.Printf("Found %d ROMs for %s.\n", len(roms), platform)
	destDir := filepath.Join(pocketRoot, "Assets", platform, "common")
	_ = os.MkdirAll(destDir, 0755)

	for _, r := range roms {
		targetFile := filepath.Join(destDir, r.FileName)
		if _, err := os.Stat(targetFile); err == nil {
			fmt.Printf("Skipping %s (already exists)\n", r.FileName)
			continue
		}
		fmt.Printf("Downloading %s to %s...\n", r.Name, targetFile)
		stream, err := client.DownloadFile(fmt.Sprintf("/api/roms/%d/content", r.ID))
		if err != nil {
			fmt.Printf("Failed to download %s: %v\n", r.Name, err)
			continue
		}
		out, err := os.Create(targetFile)
		if err != nil {
			stream.Close()
			fmt.Printf("Failed to create file: %v\n", err)
			continue
		}
		_, _ = out.ReadFrom(stream)
		out.Close()
		stream.Close()
		fmt.Printf("Downloaded %s successfully.\n", r.FileName)
	}
}

func renameGame(reader *bufio.Reader, pocketRoot string, mappings *mapping.MappingConfig) {
	fmt.Print("Enter Pocket core name (e.g. spiritualized.GBA): ")
	core, _ := reader.ReadString('\n')
	core = strings.TrimSpace(core)

	platform := pocket.CoreToRomMPlatform[core]
	if platform == "" {
		platform = core
	}

	fmt.Print("Enter current local ROM file name (e.g. poke_red.gba): ")
	localROM, _ := reader.ReadString('\n')
	localROM = strings.TrimSpace(localROM)

	fmt.Print("Enter remote RomM canonical file name (e.g. Pokemon - Fire Red Version (USA).gba): ")
	remoteROM, _ := reader.ReadString('\n')
	remoteROM = strings.TrimSpace(remoteROM)

	results, err := renamer.RenameROMAndSave(pocketRoot, platform, core, localROM, remoteROM, mappings)
	if err != nil {
		fmt.Printf("Error during rename: %v\n", err)
		return
	}

	for _, res := range results {
		if res.Error != nil {
			fmt.Printf("Failed to rename %s (%s): %v\n", res.OriginalPath, res.Type, res.Error)
		} else {
			fmt.Printf("Renamed %s [%s] -> %s\n", filepath.Base(res.OriginalPath), res.Type, filepath.Base(res.NewPath))
		}
	}

	_ = mappings.SaveMappingConfig(mappingFilePath)
	fmt.Println("Updated mappings saved to", mappingFilePath)
}

func viewMappings(mappings *mapping.MappingConfig) {
	fmt.Println("\n--- Registered ROM & Save Renames ---")
	if len(mappings.GameRenames) == 0 {
		fmt.Println("No custom game renames registered.")
	}
	for local, remote := range mappings.GameRenames {
		fmt.Printf("  ROM:  %s  -->  %s\n", local, remote)
	}
	for local, remote := range mappings.SaveRenames {
		fmt.Printf("  SAVE: %s  -->  %s\n", local, remote)
	}
}
