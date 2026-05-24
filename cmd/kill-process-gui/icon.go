package main

import (
	_ "embed"

	"fyne.io/fyne/v2"
)

//go:embed icon.png
var appIconData []byte

var appIcon = fyne.NewStaticResource("icon.png", appIconData)
