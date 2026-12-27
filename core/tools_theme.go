package core

import (
	"fmt"
	"image/color"
	"math"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

var activeTheme *appTheme = nil

type appTheme struct {
	mu            sync.Mutex
	variant       fyne.ThemeVariant
	regular       fyne.Resource
	bold          fyne.Resource
	fontRegularTT *opentype.Font
	fontBoldTT    *opentype.Font
	faceCache     map[string]font.Face
}

func (t *appTheme) Init() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.variant = theme.VariantDark
	//t.variant = theme.VariantLight
}

func (t *appTheme) SetVariant(variant fyne.ThemeVariant) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.variant = variant
}

func (t *appTheme) SetFonts(style fyne.TextStyle, font fyne.Resource) {
	t.mu.Lock()
	defer t.mu.Unlock()

	switch {
	case style.Bold:
		t.bold = font
		if font != nil {
			if tt, err := opentype.Parse(font.Content()); err == nil {
				t.fontBoldTT = tt
			}
		}
	default:
		t.regular = font
		if font != nil {
			if tt, err := opentype.Parse(font.Content()); err == nil {
				t.fontRegularTT = tt
			}
		}
	}
}

func (t *appTheme) GetFontFace(style fyne.TextStyle, size float32) font.Face {
	t.mu.Lock()
	defer t.mu.Unlock()

	var tt *opentype.Font
	if style.Bold {
		tt = t.fontBoldTT
	} else {
		tt = t.fontRegularTT
	}
	if tt == nil {
		return nil
	}

	styleBits := 0
	if style.Bold {
		styleBits |= 1 << 0
	}
	if style.Italic {
		styleBits |= 1 << 1
	}
	if style.Monospace {
		styleBits |= 1 << 2
	}

	key := fmt.Sprintf("%d-%f", styleBits, size)
	if face, ok := t.faceCache[key]; ok {
		return face
	}

	scale := Window.Canvas().Scale()
	dpi := math.Round(96 * float64(scale))
	pt := math.Round(float64(size) * 72.0 / dpi)

	face, err := opentype.NewFace(tt, &opentype.FaceOptions{
		Size:    pt,
		DPI:     dpi,
		Hinting: font.HintingVertical,
	})
	if err != nil {
		return nil
	}

	if t.faceCache == nil {
		t.faceCache = make(map[string]font.Face)
	}
	t.faceCache[key] = face

	return face
}

func (t *appTheme) GetFont(style fyne.TextStyle) *opentype.Font {
	t.mu.Lock()
	defer t.mu.Unlock()

	if style.Bold {
		return t.fontBoldTT
	}
	return t.fontRegularTT
}

func (t *appTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if t.variant == theme.VariantLight {
		return t.lightColor(name)
	}
	return t.darkColor(name)
}

func (t *appTheme) Font(style fyne.TextStyle) fyne.Resource {
	if style.Bold {
		return t.bold
	}
	return t.regular
}

func (t *appTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (t *appTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {

	case theme.SizeNameSeparatorThickness:
		return 1

	case theme.SizeNameInlineIcon:
		return 20

	case theme.SizeNameInnerPadding:
		return 8

	case theme.SizeNameLineSpacing:
		return 4

	case theme.SizeNamePadding:
		return 4

	case theme.SizeNameScrollBar:
		return 3

	case theme.SizeNameScrollBarSmall:
		return 3

	case theme.SizeNameText:
		return 14

	case theme.SizeNameHeadingText:
		return 24

	case theme.SizeNameSubHeadingText:
		return 18

	case theme.SizeNameCaptionText:
		return 11

	case theme.SizeNameInputBorder:
		return 1

	case theme.SizeNameInputRadius:
		return 5

	case theme.SizeNameSelectionRadius:
		return 3

	case theme.SizeNameScrollBarRadius:
		return 3

	case theme.SizeNameWindowButtonHeight:
		return 16

	case theme.SizeNameWindowButtonRadius:
		return 8

	case theme.SizeNameWindowButtonIcon:
		return 14

	case theme.SizeNameWindowTitleBarHeight:
		return 26

	case SizeLayoutPadding:
		return 12

	case SizePanelBorderRadius:
		return 6

	case SizePanelTitle:
		return 16

	case SizePanelSubTitle:
		return 14

	case SizePanelBottomText:
		return 12

	case SizePanelContent:
		return 24

	case SizePanelTitleSmall:
		return 14

	case SizePanelSubTitleSmall:
		return 13

	case SizePanelBottomTextSmall:
		return 10

	case SizePanelContentSmall:
		return 20

	case SizePanelWidth:
		return 320

	case SizePanelHeight:
		return 110

	case SizeActionBtnWidth:
		return 40

	case SizeActionBtnGap:
		return 6

	case SizeTickerBorderRadius:
		return 6

	case SizeTickerWidth:
		return 120

	case SizeTickerHeight:
		return 46

	case SizeTickerTitle:
		return 11

	case SizeTickerContent:
		return 18

	case SizeNotificationText:
		return 14

	case SizeCompletionText:
		return 14

	case SizePaddingPanelLeft:
		return 6

	case SizePaddingPanelTop:
		return 6

	case SizePaddingPanelRight:
		return 6

	case SizePaddingPanelBottom:
		return 6

	case SizePaddingTickerLeft:
		return 4

	case SizePaddingTickerTop:
		return 4

	case SizePaddingTickerRight:
		return 4

	case SizePaddingTickerBottom:
		return 4

	default:
		return 0
	}
}

func (t *appTheme) GetColor(name fyne.ThemeColorName) color.Color {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.Color(name, t.variant)
}

func (t *appTheme) lightColor(name fyne.ThemeColorName) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return color.RGBA{255, 255, 255, 255}
	case theme.ColorNameButton:
		return color.RGBA{240, 243, 246, 255}
	case theme.ColorNameDisabledButton:
		return color.RGBA{245, 245, 245, 255}
	case theme.ColorNameMenuBackground:
		return color.RGBA{240, 243, 246, 255}
	case theme.ColorNameDisabled:
		return color.RGBA{230, 230, 230, 255}
	case theme.ColorNameInputBorder:
		return color.RGBA{230, 230, 230, 255}
	case theme.ColorNameError:
		return color.RGBA{235, 100, 100, 255}
	case theme.ColorNameFocus:
		return color.RGBA{100, 160, 255, 64}
	case theme.ColorNamePrimary:
		return color.RGBA{190, 220, 255, 255}
	case theme.ColorNameSelection:
		return color.RGBA{140, 180, 230, 64}
	case theme.ColorNameForeground:
		return color.RGBA{45, 45, 45, 255}
	case theme.ColorNameForegroundOnError:
		return color.RGBA{74, 74, 74, 255}
	case theme.ColorNameForegroundOnPrimary:
		return color.RGBA{74, 74, 74, 255}
	case theme.ColorNameForegroundOnSuccess:
		return color.RGBA{74, 74, 74, 255}
	case theme.ColorNameForegroundOnWarning:
		return color.RGBA{74, 74, 74, 255}
	case theme.ColorNameHeaderBackground:
		return color.RGBA{250, 250, 250, 255}
	case theme.ColorNameHover:
		return color.RGBA{0, 0, 0, 15}
	case theme.ColorNameHyperlink:
		return color.RGBA{100, 160, 255, 255}
	case theme.ColorNameInputBackground:
		return color.RGBA{245, 245, 245, 255}
	case theme.ColorNameOverlayBackground:
		return color.RGBA{128, 128, 128, 128}
	case theme.ColorNamePlaceHolder:
		return color.RGBA{150, 150, 150, 255}
	case theme.ColorNamePressed:
		return color.RGBA{0, 0, 0, 25}
	case theme.ColorNameScrollBar:
		return color.RGBA{160, 160, 160, 180}
	case theme.ColorNameScrollBarBackground:
		return color.RGBA{0, 0, 0, 0}
	case theme.ColorNameShadow:
		return color.RGBA{0, 0, 0, 0}
	case theme.ColorNameSeparator:
		return color.RGBA{230, 230, 230, 255}
	case theme.ColorNameSuccess:
		return color.RGBA{200, 250, 195, 255}
	case theme.ColorNameWarning:
		return color.RGBA{250, 220, 170, 255}

	case ColorNamePanelBG:
		return color.RGBA{240, 243, 246, 255}
	case ColorNamePanelPlaceholder:
		return color.RGBA{160, 160, 160, 168}
	case ColorNameTickerBG:
		return color.RGBA{240, 243, 246, 255}
	case ColorNameRed:
		return color.RGBA{255, 190, 190, 255}
	case ColorNameDarkRed:
		return color.RGBA{240, 150, 150, 255}
	case ColorNameGreen:
		return color.RGBA{190, 245, 190, 255}
	case ColorNameDarkGreen:
		return color.RGBA{160, 230, 160, 255}
	case ColorNameBlue:
		return color.RGBA{180, 225, 245, 255}
	case ColorNameLightPurple:
		return color.RGBA{240, 225, 250, 255}
	case ColorNameLightBlue:
		return color.RGBA{220, 240, 255, 255}
	case ColorNameLightOrange:
		return color.RGBA{255, 230, 210, 255}
	case ColorNameOrange:
		return color.RGBA{255, 225, 200, 255}
	case ColorNameYellow:
		return color.RGBA{255, 255, 210, 255}
	case ColorNameTeal:
		return color.RGBA{225, 245, 245, 255}
	case ColorNameDarkGrey:
		return color.RGBA{235, 235, 235, 255}
	case ColorNameTransparent:
		return color.RGBA{0, 0, 0, 0}

	default:
		return color.RGBA{255, 255, 255, 255}
	}
}

func (t *appTheme) darkColor(name fyne.ThemeColorName) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return color.RGBA{R: 13, G: 20, B: 33, A: 255}
	case theme.ColorNameButton:
		return color.RGBA{R: 40, G: 41, B: 46, A: 255}
	case theme.ColorNameDisabledButton:
		return color.RGBA{R: 40, G: 41, B: 46, A: 255}
	case theme.ColorNameDisabled:
		return color.RGBA{R: 57, G: 57, B: 58, A: 255}
	case theme.ColorNameError:
		return color.RGBA{R: 198, G: 40, B: 40, A: 255}
	case theme.ColorNameFocus:
		return color.RGBA{R: 0, G: 122, B: 204, A: 255}
	case theme.ColorNameForeground:
		return color.RGBA{R: 255, G: 255, B: 255, A: 255}
	case theme.ColorNameForegroundOnError:
		return color.RGBA{R: 255, G: 255, B: 255, A: 255}
	case theme.ColorNameForegroundOnPrimary:
		return color.RGBA{R: 255, G: 255, B: 255, A: 255}
	case theme.ColorNameForegroundOnSuccess:
		return color.RGBA{R: 255, G: 255, B: 255, A: 255}
	case theme.ColorNameForegroundOnWarning:
		return color.RGBA{R: 255, G: 255, B: 255, A: 255}
	case theme.ColorNameHeaderBackground:
		return color.RGBA{R: 27, G: 27, B: 27, A: 255}
	case theme.ColorNameHover:
		return color.RGBA{R: 15, G: 15, B: 15, A: 15}
	case theme.ColorNameHyperlink:
		return color.RGBA{R: 0, G: 108, B: 255, A: 255}
	case theme.ColorNameInputBackground:
		return color.RGBA{R: 32, G: 32, B: 35, A: 255}
	case theme.ColorNameInputBorder:
		return color.RGBA{R: 57, G: 57, B: 58, A: 255}
	case theme.ColorNameMenuBackground:
		return color.RGBA{R: 40, G: 41, B: 46, A: 255}
	case theme.ColorNameOverlayBackground:
		return color.RGBA{R: 0, G: 0, B: 0, A: 128}
	case theme.ColorNamePlaceHolder:
		return color.RGBA{R: 178, G: 178, B: 178, A: 255}
	case theme.ColorNamePressed:
		return color.RGBA{R: 0, G: 0, B: 0, A: 0}
	case theme.ColorNamePrimary:
		return color.RGBA{R: 0, G: 122, B: 204, A: 255}
	case theme.ColorNameScrollBar:
		return color.RGBA{R: 50, G: 53, B: 70, A: 255}
	case theme.ColorNameScrollBarBackground:
		return color.RGBA{R: 0, G: 0, B: 0, A: 0}
	case theme.ColorNameSelection:
		return color.RGBA{R: 0, G: 122, B: 204, A: 255}
	case theme.ColorNameSeparator:
		return color.RGBA{R: 64, G: 64, B: 64, A: 255}
	case theme.ColorNameShadow:
		return color.RGBA{R: 0, G: 0, B: 0, A: 0}
	case theme.ColorNameSuccess:
		return color.RGBA{R: 67, G: 244, B: 54, A: 255}
	case theme.ColorNameWarning:
		return color.RGBA{R: 200, G: 120, B: 0, A: 255}
	case ColorNamePanelBG:
		return color.RGBA{R: 50, G: 53, B: 70, A: 255}
	case ColorNamePanelPlaceholder:
		return color.RGBA{R: 20, G: 22, B: 30, A: 200}
	case ColorNameTickerBG:
		return color.RGBA{R: 50, G: 53, B: 70, A: 255}
	case ColorNameRed:
		return color.RGBA{R: 100, G: 29, B: 29, A: 255} // 0xFF641D1D
	case ColorNameDarkRed:
		return color.RGBA{R: 74, G: 18, B: 18, A: 255} // 0xFF4A1212
	case ColorNameGreen:
		return color.RGBA{R: 15, G: 79, B: 52, A: 255} // 0xFF0F4F34
	case ColorNameDarkGreen:
		return color.RGBA{R: 11, G: 51, B: 34, A: 255} // 0xFF0B3322
	case ColorNameBlue:
		return color.RGBA{R: 44, G: 94, B: 169, A: 255} // 0xFF2C5EA9
	case ColorNameLightBlue:
		return color.RGBA{R: 76, G: 121, B: 175, A: 255} // 0xFF4C79AF
	case ColorNameLightPurple:
		return color.RGBA{R: 154, G: 132, B: 184, A: 255} // 0xFF9A84B8
	case ColorNameLightOrange:
		return color.RGBA{R: 180, G: 121, B: 76, A: 255} // 0xFFB4794C
	case ColorNameOrange:
		return color.RGBA{R: 145, G: 80, B: 39, A: 255} // 0xFF915027
	case ColorNameYellow:
		return color.RGBA{R: 146, G: 127, B: 50, A: 255} // 0xFF927F32
	case ColorNameTeal:
		return color.RGBA{R: 29, G: 118, B: 103, A: 255} // 0xFF1D7667 (Flutter lightGreen)
	case ColorNameDarkGrey:
		return color.RGBA{R: 40, G: 40, B: 40, A: 255}
	case ColorNameTransparent:
		return color.RGBA{R: 0, G: 0, B: 0, A: 0}
	default:
		return color.RGBA{R: 13, G: 20, B: 33, A: 255}
	}
}

func (t *appTheme) Destroy() {
	t.mu.Lock()
	defer t.mu.Unlock()
	for k, f := range t.faceCache {
		if of, ok := f.(*opentype.Face); ok {
			_ = of.Close()
		}
		delete(t.faceCache, k)
	}

	t.faceCache = nil
	t.fontRegularTT = nil
	t.fontBoldTT = nil
	t.regular = nil
	t.bold = nil
}

func RegisterThemeManager() *appTheme {
	if activeTheme == nil {
		activeTheme = &appTheme{}
	}
	return activeTheme
}

func UseTheme() *appTheme {
	return activeTheme
}
