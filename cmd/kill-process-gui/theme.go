package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

type portTheme struct{}

func (portTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return bg
	case theme.ColorNameForeground:
		return color.NRGBA{R: 15, G: 25, B: 34, A: 255}
	case theme.ColorNamePrimary:
		return color.NRGBA{R: 31, G: 122, B: 140, A: 255}
	case theme.ColorNameInputBackground:
		return surface
	case theme.ColorNameInputBorder:
		return border
	case theme.ColorNameButton:
		return surface
	case theme.ColorNameSeparator:
		return softBorder
	case theme.ColorNameHover:
		return color.NRGBA{R: 236, G: 247, B: 249, A: 255}
	case theme.ColorNameSelection:
		return color.NRGBA{R: 209, G: 236, B: 241, A: 255}
	case theme.ColorNameError:
		return color.NRGBA{R: 217, G: 75, B: 75, A: 255}
	}
	return theme.DefaultTheme().Color(name, variant)
}

func (portTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (portTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (portTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNamePadding:
		return 10
	case theme.SizeNameInnerPadding:
		return 8
	case theme.SizeNameInputRadius:
		return 8
	case theme.SizeNameSelectionRadius:
		return 8
	case theme.SizeNameText:
		return 15
	case theme.SizeNameHeadingText:
		return 22
	}
	return theme.DefaultTheme().Size(name)
}
