package dbdata

import _ "embed"

//go:embed options.json
var OptionsJSON []byte

//go:embed overlay.toml
var OverlayTOML []byte
