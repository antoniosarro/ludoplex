package parser

// Prime part suffixes that appear after item names
// Ordered from longest to shortest for proper matching
var PrimePartSuffixes = []string{
	"Prime Systems Blueprint",
	"Prime Chassis Blueprint",
	"Prime Neuroptics Blueprint",
	"Prime Cerebrum Blueprint",
	"Prime Carapace Blueprint",
	"Prime Harness Blueprint",
	"Prime Wings Blueprint",
	"Prime Blueprint",
	"Prime Systems",
	"Prime Chassis",
	"Prime Neuroptics",
	"Prime Barrel",
	"Prime Stock",
	"Prime Receiver",
	"Prime Blade",
	"Prime Handle",
	"Prime Hilt",
	"Prime Head",
	"Prime Grip",
	"Prime String",
	"Prime Lower Limb",
	"Prime Upper Limb",
	"Prime Disc",
	"Prime Gauntlet",
	"Prime Stars",
	"Prime Pouch",
	"Prime Link",
	"Prime Carapace",
	"Prime Cerebrum",
	"Prime Wings",
	"Prime Harness",
	"Prime Boot",
	"Prime Ornament",
	"Prime Band",
	"Prime Buckle",
	"Prime Chain",
	"Prime Set",
	"Prime",
}

// Common OCR misreadings and their corrections
var OCRCorrections = map[string]string{
	// Prime variations
	"Pr1me":  "Prime",
	"Prlme":  "Prime",
	"Pnme":   "Prime",
	"Prme":   "Prime",
	"Prine":  "Prime",
	"Primne": "Prime",
	"Prirne": "Prime",
	"Frime":  "Prime", // Common OCR error
	"Prim ":  "Prime ",
	// Blueprint variations
	"B1ueprint":  "Blueprint",
	"81ueprint":  "Blueprint",
	"Blueprlnt":  "Blueprint",
	"Bluepnnt":   "Blueprint",
	"Blueprint":  "Blueprint",
	"Biueprint":  "Blueprint",
	"Bliueprint": "Blueprint",
	"8lueprint":  "Blueprint",
	"BIueprint":  "Blueprint",

	// Part variations
	"Recei ver":   "Receiver",
	"Rece1ver":    "Receiver",
	"Recelver":    "Receiver",
	"Barre1":      "Barrel",
	"Barre!":      "Barrel",
	"8arrel":      "Barrel",
	"Neurotics":   "Neuroptics",
	"Neuraptics":  "Neuroptics",
	"Neurop tics": "Neuroptics",
	"Chass1s":     "Chassis",
	"Chassls":     "Chassis",
	"Chassis":     "Chassis",
	"Sys tems":    "Systems",
	"Syslems":     "Systems",
	"Hand1e":      "Handle",
	"B1ade":       "Blade",
	"8lade":       "Blade",
	"Gr1p":        "Grip",
	"Str1ng":      "String",
	"L1mb":        "Limb",
	"Carapac e":   "Carapace",
	"Cerebr um":   "Cerebrum",
	"W1ngs":       "Wings",
	"Harnes s":    "Harness",
	"Ornamen t":   "Ornament",
	"0rnament":    "Ornament",
	"St0ck":       "Stock",

	// Forma variations
	"F0rma":  "Forma",
	"Forrna": "Forma",
	"Forrma": "Forma",

	// Frame name corrections
	"8ronco":  "Bronco",
	"8urston": "Burston",
	"8raton":  "Braton",
	"8oltor":  "Boltor",
	"Par1s":   "Paris",
}

// Known Warframe Prime names
var KnownPrimeFrames = []string{
	"Ash", "Atlas", "Banshee", "Baruuk", "Caliban", "Chroma", "Citrine",
	"Dagath", "Ember", "Equinox", "Excalibur", "Frost", "Gara", "Garuda",
	"Gauss", "Grendel", "Harrow", "Hildryn", "Hydroid", "Inaros", "Ivara",
	"Khora", "Koumei", "Lavos", "Limbo", "Loki", "Mag", "Mesa", "Mirage",
	"Nekros", "Nezha", "Nidus", "Nova", "Nyx", "Oberon", "Octavia",
	"Protea", "Revenant", "Rhino", "Saryn", "Sevagoth", "Styanax",
	"Titania", "Trinity", "Valkyr", "Vauban", "Volt", "Wisp", "Wukong",
	"Xaku", "Yareli", "Zephyr",
}

// Known Prime weapons
var KnownPrimeWeapons = []string{
	"Akbronco", "Akbolto", "Akjagara", "Aklato", "Aklex", "Akstiletto",
	"Aksomati", "Akvasto", "Ankyros", "Baza", "Bo", "Boltace", "Boltor",
	"Braton", "Bronco", "Burston", "Cernos", "Corinth", "Dakra", "Destreza",
	"Dethcube", "Djinn", "Dual Kamas", "Euphona", "Fang", "Fragor",
	"Galatine", "Glaive", "Gram", "Helios", "Hikou", "Karyst", "Kavasa",
	"Kogake", "Kronen", "Latron", "Lex", "Magnus", "Nami Skyla",
	"Nikana", "Obex", "Orthos", "Orvius", "Pandero", "Pangolin", "Paris",
	"Pyrana", "Reaper", "Redeemer", "Rubico", "Scindo", "Shade", "Sibear",
	"Silva & Aegis", "Sybaris", "Soma", "Spira", "Stradavar",
	"Tekko", "Tiberon", "Tigris", "Tipedo", "Vasto", "Vectis", "Venka",
	"Volnus", "Wyrm", "Zakti", "Zaku", "Zenith",
}

// Special items that can drop from relics
var SpecialItems = []string{
	"Forma Blueprint",
	"Forma",
	"Orokin Cell",
	"Argon Crystal",
	"Ayatan Amber Star",
	"Ayatan Cyan Star",
	"Exilus Adapter Blueprint",
	"Riven Sliver",
}

// Characters to strip from OCR output
var StripChars = []rune{
	'|', '\\', '/', '[', ']', '{', '}', '<', '>', '~', '`', '@', '#', '$',
	'%', '^', '&', '*', '(', ')', '+', '=', '_', '"', '\'', ';', ':', '!',
}
