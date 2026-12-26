package web

import "embed"

// FS embeds only the static web panel assets (excluding Go source files).
//
//go:embed *.html *.css *.js *.svg js/*.js
var FS embed.FS

// AppFS is the main screen shown by the separate interface program (ui/). It holds no secrets.
//
//go:embed app
var AppFS embed.FS
