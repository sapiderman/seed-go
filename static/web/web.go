package web

import "embed"

// StaticWeb holds the files served under /web/.
//
//go:embed index.html 404.html cover.html static
var StaticWeb embed.FS
