package pocket

// CoreMapping maps Analogue Pocket core names to RomM platform slugs.
var CoreToRomMPlatform = map[string]string{
	"spiritualized.GBA":    "gba",
	"spiritualized.GBC":    "gbc",
	"spiritualized.GB":     "gb",
	"spiritualized.GG":     "gamegear",
	"spiritualized.SMS":    "mastersystem",
	"spiritualized.Genesis": "megadrive",
	"agg23.snes":           "snes",
	"agg23.nes":            "nes",
	"Spiritualized.NeoGeo": "neogeo",
	"Spiritualized.PCE":    "pce",
	"Spiritualized.NGPC":   "ngpc",
	"Spiritualized.WS":     "wonderswan",
	"Spiritualized.WSC":    "wonderswancolor",
	"joshcampbell191.lynx": "lynx",
}

// RomMPlatformToCore maps RomM platform slugs back to standard Pocket core names and asset paths.
var RomMToCore = map[string]string{
	"gba":             "spiritualized.GBA",
	"gbc":             "spiritualized.GBC",
	"gb":              "spiritualized.GB",
	"gamegear":        "spiritualized.GG",
	"mastersystem":    "spiritualized.SMS",
	"megadrive":       "spiritualized.Genesis",
	"snes":            "agg23.snes",
	"nes":             "agg23.nes",
	"neogeo":          "Spiritualized.NeoGeo",
	"pce":             "Spiritualized.PCE",
	"ngpc":            "Spiritualized.NGPC",
	"wonderswan":      "Spiritualized.WS",
	"wonderswancolor": "Spiritualized.WSC",
	"lynx":            "joshcampbell191.lynx",
}

// Common ROM asset directories on Analogue Pocket
var PlatformToAssetDir = map[string]string{
	"gba":          "pocket/Assets/gba/common",
	"gbc":          "pocket/Assets/gbc/common",
	"gb":           "pocket/Assets/gb/common",
	"gamegear":     "pocket/Assets/gg/common",
	"mastersystem": "pocket/Assets/sms/common",
	"megadrive":    "pocket/Assets/genesis/common",
	"snes":         "pocket/Assets/snes/common",
	"nes":          "pocket/Assets/nes/common",
}
