// Package web embeds the static kiosk UI served by meshthing.
package web

import "embed"

// FS holds index.html, app.js, world.js, and style.css.
//
//go:embed index.html app.js world.js style.css
var FS embed.FS
