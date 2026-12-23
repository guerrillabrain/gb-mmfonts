package main

import (
	"embed"
	"strings"
)

//go:embed fonts/*.woff2
var embeddedFonts embed.FS

//go:embed licenses/*.txt
var embeddedLicenses embed.FS

const DefaultFontID = "roboto"

type FontFace struct {
	Family string `json:"family"`
	File   string `json:"file"`
	Weight string `json:"weight"`
	Style  string `json:"style"`
}

type FontSpec struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Bundled     bool       `json:"bundled"`
	License     string     `json:"license"`
	LicenseFile string     `json:"license_file,omitempty"`
	FontFamily  string     `json:"font_family"`
	Faces       []FontFace `json:"faces,omitempty"`
}

var fontCatalog = []FontSpec{
	{
		ID:          "roboto",
		Name:        "Roboto",
		Bundled:     true,
		License:     "SIL Open Font License 1.1",
		LicenseFile: "LICENSE-Roboto.txt",
		FontFamily:  "'GB Roboto', 'Roboto', -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif",
		Faces: []FontFace{
			{Family: "GB Roboto", File: "roboto-latin-wght-normal.woff2", Weight: "100 900", Style: "normal"},
			{Family: "GB Roboto", File: "roboto-latin-wght-italic.woff2", Weight: "100 900", Style: "italic"},
		},
	},
	{
		ID:          "inter",
		Name:        "Inter",
		Bundled:     true,
		License:     "SIL Open Font License 1.1",
		LicenseFile: "LICENSE-Inter.txt",
		FontFamily:  "'GB Inter', 'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif",
		Faces: []FontFace{
			{Family: "GB Inter", File: "inter-latin-wght-normal.woff2", Weight: "100 900", Style: "normal"},
			{Family: "GB Inter", File: "inter-latin-wght-italic.woff2", Weight: "100 900", Style: "italic"},
		},
	},
	{
		ID:          "open-sans",
		Name:        "Open Sans",
		Bundled:     true,
		License:     "SIL Open Font License 1.1",
		LicenseFile: "LICENSE-Open-Sans.txt",
		FontFamily:  "'GB Open Sans', 'Open Sans', -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif",
		Faces: []FontFace{
			{Family: "GB Open Sans", File: "open-sans-latin-wght-normal.woff2", Weight: "300 800", Style: "normal"},
			{Family: "GB Open Sans", File: "open-sans-latin-wght-italic.woff2", Weight: "300 800", Style: "italic"},
		},
	},
	{
		ID:         "arial",
		Name:       "Arial",
		Bundled:    false,
		License:    "System / Proprietary (Monotype) — uses device font",
		FontFamily: "'Arial', 'Liberation Sans', 'Helvetica Neue', Helvetica, sans-serif",
	},
	{
		ID:          "poppins",
		Name:        "Poppins",
		Bundled:     true,
		License:     "SIL Open Font License 1.1",
		LicenseFile: "LICENSE-Poppins.txt",
		FontFamily:  "'GB Poppins', 'Poppins', -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif",
		Faces: []FontFace{
			{Family: "GB Poppins", File: "poppins-latin-400-normal.woff2", Weight: "400", Style: "normal"},
			{Family: "GB Poppins", File: "poppins-latin-400-italic.woff2", Weight: "400", Style: "italic"},
			{Family: "GB Poppins", File: "poppins-latin-500-normal.woff2", Weight: "500", Style: "normal"},
			{Family: "GB Poppins", File: "poppins-latin-500-italic.woff2", Weight: "500", Style: "italic"},
			{Family: "GB Poppins", File: "poppins-latin-600-normal.woff2", Weight: "600", Style: "normal"},
			{Family: "GB Poppins", File: "poppins-latin-600-italic.woff2", Weight: "600", Style: "italic"},
			{Family: "GB Poppins", File: "poppins-latin-700-normal.woff2", Weight: "700", Style: "normal"},
			{Family: "GB Poppins", File: "poppins-latin-700-italic.woff2", Weight: "700", Style: "italic"},
		},
	},
	{
		ID:          "montserrat",
		Name:        "Montserrat",
		Bundled:     true,
		License:     "SIL Open Font License 1.1",
		LicenseFile: "LICENSE-Montserrat.txt",
		FontFamily:  "'GB Montserrat', 'Montserrat', -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif",
		Faces: []FontFace{
			{Family: "GB Montserrat", File: "montserrat-latin-wght-normal.woff2", Weight: "100 900", Style: "normal"},
			{Family: "GB Montserrat", File: "montserrat-latin-wght-italic.woff2", Weight: "100 900", Style: "italic"},
		},
	},
	{
		ID:         "google-sans",
		Name:       "Google Sans",
		Bundled:    false,
		License:    "Proprietary (Google) — uses device font with fallback",
		FontFamily: "'Google Sans', 'Product Sans', 'Roboto', -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif",
	},
	{
		ID:         "helvetica-neue",
		Name:       "Helvetica Neue",
		Bundled:    false,
		License:    "System / Commercial (Monotype) — uses device font with fallback",
		FontFamily: "'Helvetica Neue', Helvetica, Arial, sans-serif",
	},
	{
		ID:          "geist",
		Name:        "Geist",
		Bundled:     true,
		License:     "SIL Open Font License 1.1",
		LicenseFile: "LICENSE-Geist.txt",
		FontFamily:  "'GB Geist', 'Geist', -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif",
		Faces: []FontFace{
			{Family: "GB Geist", File: "geist-latin-wght-normal.woff2", Weight: "100 900", Style: "normal"},
			{Family: "GB Geist", File: "geist-latin-wght-italic.woff2", Weight: "100 900", Style: "italic"},
		},
	},
	{
		ID:         "helvetica",
		Name:       "Helvetica",
		Bundled:    false,
		License:    "System / Commercial (Monotype/Haas) — uses device font with fallback",
		FontFamily: "'Helvetica', 'Helvetica Neue', Arial, sans-serif",
	},
	{
		ID:         "pingfang-sc",
		Name:       "PingFang SC",
		Bundled:    false,
		License:    "System / Proprietary (Apple) — uses device font with fallback",
		FontFamily: "'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', 'Noto Sans CJK SC', sans-serif",
	},
	{
		ID:          "lato",
		Name:        "Lato",
		Bundled:     true,
		License:     "SIL Open Font License 1.1",
		LicenseFile: "LICENSE-Lato.txt",
		FontFamily:  "'GB Lato', 'Lato', -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif",
		Faces: []FontFace{
			{Family: "GB Lato", File: "lato-latin-400-normal.woff2", Weight: "400", Style: "normal"},
			{Family: "GB Lato", File: "lato-latin-400-italic.woff2", Weight: "400", Style: "italic"},
			{Family: "GB Lato", File: "lato-latin-700-normal.woff2", Weight: "700", Style: "normal"},
			{Family: "GB Lato", File: "lato-latin-700-italic.woff2", Weight: "700", Style: "italic"},
		},
	},
	{
		ID:          "source-sans",
		Name:        "Source Sans",
		Bundled:     true,
		License:     "SIL Open Font License 1.1",
		LicenseFile: "LICENSE-Source-Sans-3.txt",
		FontFamily:  "'GB Source Sans 3', 'Source Sans 3', 'Source Sans Pro', -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif",
		Faces: []FontFace{
			{Family: "GB Source Sans 3", File: "source-sans-3-latin-wght-normal.woff2", Weight: "200 900", Style: "normal"},
			{Family: "GB Source Sans 3", File: "source-sans-3-latin-wght-italic.woff2", Weight: "200 900", Style: "italic"},
		},
	},
	{
		ID:         "proxima-nova",
		Name:       "Proxima Nova",
		Bundled:    false,
		License:    "Commercial / Proprietary (Mark Simonson) — uses device font with fallback",
		FontFamily: "'Proxima Nova', 'Montserrat', -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif",
	},
	{
		ID:         "times-new-roman",
		Name:       "Times New Roman",
		Bundled:    false,
		License:    "System / Proprietary (Monotype) — uses device font with fallback",
		FontFamily: "'Times New Roman', Times, 'Liberation Serif', Georgia, serif",
	},
}

var fontByID = func() map[string]FontSpec {
	m := make(map[string]FontSpec, len(fontCatalog))
	for _, f := range fontCatalog {
		m[f.ID] = f
	}
	return m
}()

func resolveFont(id string) FontSpec {
	key := strings.ToLower(strings.TrimSpace(id))
	if spec, ok := fontByID[key]; ok {
		return spec
	}
	return fontByID[DefaultFontID]
}
