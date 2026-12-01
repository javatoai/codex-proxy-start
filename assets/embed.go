// Package assets provides immutable copies of the shared product artwork.
package assets

import _ "embed"

//go:generate go run ../cmd/generate-icons -output .

//go:embed proxy-start-source.png
var logoPNG string

//go:embed proxy-start-32.png
var iconPNG string

// LogoPNG returns the full-size source for generating the native icons.
func LogoPNG() []byte { return []byte(logoPNG) }

// IconPNG returns the generated 32px native window and notification-tray icon.
func IconPNG() []byte { return []byte(iconPNG) }
