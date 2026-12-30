// Package assets embeds the files kd ships: default configuration, templates, skills, system doc.
package assets

import (
	"embed"
	"io/fs"
)

//go:embed defaults templates skills system.md
var files embed.FS

// DefaultConfig is the embedded default configuration (TOML).
func DefaultConfig() []byte {
	b, err := files.ReadFile("defaults/config.toml")
	if err != nil {
		panic(err) // embedded at build time
	}
	return b
}

// Template returns the embedded template of a document type.
func Template(typeName string) ([]byte, error) {
	return files.ReadFile("templates/" + typeName + ".md")
}

// SystemDoc is the embedded system documentation (placeholders unfilled).
func SystemDoc() string {
	b, err := files.ReadFile("system.md")
	if err != nil {
		panic(err)
	}
	return string(b)
}

// FS exposes the embedded tree (read-only).
func FS() fs.FS { return files }
