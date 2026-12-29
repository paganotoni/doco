package docs

import "embed"

//go:embed index.md getting_started.md assets/banner.png assets/logo.png assets/logo-dark.png assets/favicon.png assets/preview.png _init_meta.md
var InitFiles embed.FS
