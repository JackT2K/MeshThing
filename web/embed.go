// Package web embeds the static kiosk UI served by meshthing.
package web

import "embed"

// FS holds index.html, app.js, world.js, style.css, and offline map detail.
//
//go:embed index.html app.js world.js predictive.js style.css map/*.json map/*.bin
var FS embed.FS
