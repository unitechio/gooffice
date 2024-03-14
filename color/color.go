package color

import (
	_d "fmt"

	_a "bitbucket.org/shenghui0779/gooffice"
)

var (
	Auto           = Color{0, 0, 0, 255, true}
	Plum           = Color{0xDD, 0xA0, 0xDD, 255, false}
	Azure          = Color{0xF0, 0xFF, 0xFF, 255, false}
	Lavender       = Color{0xE6, 0xE6, 0xFA, 255, false}
	DarkMagenta    = Color{0x8B, 0x00, 0x8B, 255, false}
	DarkViolet     = Color{0x94, 0x00, 0xD3, 255, false}
	DarkGray       = Color{0xA9, 0xA9, 0xA9, 255, false}
	Turquoise      = Color{0x40, 0xE0, 0xD0, 255, false}
	DarkGreen      = Color{0x00, 0x64, 0x00, 255, false}
	Coral          = Color{0xFF, 0x7F, 0x50, 255, false}
	Violet         = Color{0xEE, 0x82, 0xEE, 255, false}
	Fuchsia        = Color{0xFF, 0x00, 0xFF, 255, false}
	CornflowerBlue = Color{0x64, 0x95, 0xED, 255, false}
	Linen          = Color{0xFA, 0xF0, 0xE6, 255, false}
	LightCyan      = Color{0xE0, 0xFF, 0xFF, 255, false}
	Snow           = Color{0xFF, 0xFA, 0xFA, 255, false}
	Black          = Color{0x00, 0x00, 0x00, 255, false}
	GoldenRod      = Color{0xDA, 0xA5, 0x20, 255, false}
	GreenYellow    = Color{0xAD, 0xFF, 0x2F, 255, false}
	DarkSlateBlue  = Color{0x48, 0x3D, 0x8B, 255, false}
	DodgerBlue     = Color{0x1E, 0x90, 0xFF, 255, false}
	SpringGreen    = Color{0x00, 0xFF, 0x7F, 255, false}
	DeepPink       = Color{0xFF, 0x14, 0x93, 255, false}
)

// IsAuto returns true if the color is the 'Auto' type.  If the
// field doesn't support an Auto color, then black is used.
func (_ba Color) IsAuto() bool { return _ba._b }

var (
	DarkGoldenRod     = Color{0xB8, 0x86, 0x0B, 255, false}
	Cyan              = Color{0x00, 0xFF, 0xFF, 255, false}
	RoyalBlue         = Color{0x41, 0x69, 0xE1, 255, false}
	SeaGreen          = Color{0x2E, 0x8B, 0x57, 255, false}
	Wheat             = Color{0xF5, 0xDE, 0xB3, 255, false}
	OrangeRed         = Color{0xFF, 0x45, 0x00, 255, false}
	MistyRose         = Color{0xFF, 0xE4, 0xE1, 255, false}
	RosyBrown         = Color{0xBC, 0x8F, 0x8F, 255, false}
	Sienna            = Color{0xA0, 0x52, 0x2D, 255, false}
	MintCream         = Color{0xF5, 0xFF, 0xFA, 255, false}
	LightBlue         = Color{0xAD, 0xD8, 0xE6, 255, false}
	SuccessGreen      = Color{0x00, 0xCC, 0x00, 255, false}
	FireBrick         = Color{0xB2, 0x22, 0x22, 255, false}
	ForestGreen       = Color{0x22, 0x8B, 0x22, 255, false}
	DarkCyan          = Color{0x00, 0x8B, 0x8B, 255, false}
	MediumSpringGreen = Color{0x00, 0xFA, 0x9A, 255, false}
	PaleTurquoise     = Color{0xAF, 0xEE, 0xEE, 255, false}
	Maroon            = Color{0x80, 0x00, 0x00, 255, false}
)

// Color is a 24 bit color that can be converted to
// internal ECMA-376 formats as needed.
type Color struct {
	_e, _dd, _gf, _f uint8
	_b               bool
}

var (
	Lime      = Color{0x00, 0xFF, 0x00, 255, false}
	AliceBlue = Color{0xF0, 0xF8, 0xFF, 255, false}
	Bisque    = Color{0xFF, 0xE4, 0xC4, 255, false}
	DarkGrey  = Color{0xA9, 0xA9, 0xA9, 255, false}
)

// AsRGBAString is used by the various wrappers to return a pointer
// to a string containing a six digit hex RGB value.
func (_gb Color) AsRGBAString() *string {
	return _a.Stringf("\u0025\u00302\u0078\u0025\u00302\u0078\u0025\u0030\u0032\u0078\u0025\u0030\u0032\u0078", _gb._f, _gb._e, _gb._dd, _gb._gf)
}

var (
	MidnightBlue    = Color{0x19, 0x19, 0x70, 255, false}
	Crimson         = Color{0xDC, 0x14, 0x3C, 255, false}
	DeepSkyBlue     = Color{0x00, 0xBF, 0xFF, 255, false}
	Blue            = Color{0x00, 0x00, 0xFF, 255, false}
	Tan             = Color{0xD2, 0xB4, 0x8C, 255, false}
	SlateBlue       = Color{0x6A, 0x5A, 0xCD, 255, false}
	SlateGrey       = Color{0x70, 0x80, 0x90, 255, false}
	Pink            = Color{0xFF, 0xC0, 0xCB, 255, false}
	MediumSeaGreen  = Color{0x3C, 0xB3, 0x71, 255, false}
	MediumVioletRed = Color{0xC7, 0x15, 0x85, 255, false}
	HotPink         = Color{0xFF, 0x69, 0xB4, 255, false}
	SeaShell        = Color{0xFF, 0xF5, 0xEE, 255, false}
	YellowGreen     = Color{0x9A, 0xCD, 0x32, 255, false}
	Olive           = Color{0x80, 0x80, 0x00, 255, false}
	LightSteelBlue  = Color{0xB0, 0xC4, 0xDE, 255, false}
)

// RGBA constructs a new RGBA color with a given red, green, blue and alpha
// value.
func RGBA(r, g, b, a uint8) Color { return Color{r, g, b, a, false} }

var (
	LightSeaGreen        = Color{0x20, 0xB2, 0xAA, 255, false}
	Khaki                = Color{0xF0, 0xE6, 0x8C, 255, false}
	LightGrey            = Color{0xD3, 0xD3, 0xD3, 255, false}
	LightGoldenRodYellow = Color{0xFA, 0xFA, 0xD2, 255, false}
	LightGreen           = Color{0x90, 0xEE, 0x90, 255, false}
	DarkRed              = Color{0x8B, 0x00, 0x00, 255, false}
	BlanchedAlmond       = Color{0xFF, 0xEB, 0xCD, 255, false}
	LightSlateGray       = Color{0x77, 0x88, 0x99, 255, false}
	Red                  = Color{0xFF, 0x00, 0x00, 255, false}
	MediumBlue           = Color{0x00, 0x00, 0xCD, 255, false}
	DarkOrange           = Color{0xFF, 0x8C, 0x00, 255, false}
	SaddleBrown          = Color{0x8B, 0x45, 0x13, 255, false}
	Aquamarine           = Color{0x7F, 0xFF, 0xD4, 255, false}
	Gray                 = Color{0x80, 0x80, 0x80, 255, false}
)

func FromHex(s string) Color {
	if len(s) == 0 {
		return Auto
	}
	if s[0] == '#' {
		s = s[1:]
	}
	var _dda, _cg, _cgb uint8
	_db, _ := _d.Sscanf(s, "\u0025\u0030\u0032x\u0025\u0030\u0032\u0078\u0025\u0030\u0032\u0078", &_dda, &_cg, &_cgb)
	if _db == 3 {
		return RGB(_dda, _cg, _cgb)
	}
	return Auto
}

var (
	SkyBlue          = Color{0x87, 0xCE, 0xEB, 255, false}
	OliveDrab        = Color{0x6B, 0x8E, 0x23, 255, false}
	MediumAquaMarine = Color{0x66, 0xCD, 0xAA, 255, false}
	PaleGreen        = Color{0x98, 0xFB, 0x98, 255, false}
	OldLace          = Color{0xFD, 0xF5, 0xE6, 255, false}
	Salmon           = Color{0xFA, 0x80, 0x72, 255, false}
	Brown            = Color{0xA5, 0x2A, 0x2A, 255, false}
	Moccasin         = Color{0xFF, 0xE4, 0xB5, 255, false}
	Beige            = Color{0xF5, 0xF5, 0xDC, 255, false}
	DarkSlateGrey    = Color{0x2F, 0x4F, 0x4F, 255, false}
	Peru             = Color{0xCD, 0x85, 0x3F, 255, false}
	SlateGray        = Color{0x70, 0x80, 0x90, 255, false}
	Tomato           = Color{0xFF, 0x63, 0x47, 255, false}
	PaleGoldenRod    = Color{0xEE, 0xE8, 0xAA, 255, false}
	DarkSlateGray    = Color{0x2F, 0x4F, 0x4F, 255, false}
	PowderBlue       = Color{0xB0, 0xE0, 0xE6, 255, false}
	RebeccaPurple    = Color{0x66, 0x33, 0x99, 255, false}
	SandyBrown       = Color{0xF4, 0xA4, 0x60, 255, false}
	LawnGreen        = Color{0x7C, 0xFC, 0x00, 255, false}
	LightSkyBlue     = Color{0x87, 0xCE, 0xFA, 255, false}
	MediumOrchid     = Color{0xBA, 0x55, 0xD3, 255, false}
	Gold             = Color{0xFF, 0xD7, 0x00, 255, false}
	White            = Color{0xFF, 0xFF, 0xFF, 255, false}
	Yellow           = Color{0xFF, 0xFF, 0x00, 255, false}
	Purple           = Color{0x80, 0x00, 0x80, 255, false}
	WhiteSmoke       = Color{0xF5, 0xF5, 0xF5, 255, false}
	Thistle          = Color{0xD8, 0xBF, 0xD8, 255, false}
	DarkBlue         = Color{0x00, 0x00, 0x8B, 255, false}
	Cornsilk         = Color{0xFF, 0xF8, 0xDC, 255, false}
)

// RGB constructs a new RGB color with a given red, green and blue value.
func RGB(r, g, b uint8) Color { return Color{r, g, b, 255, false} }

var (
	BlueViolet      = Color{0x8A, 0x2B, 0xE2, 255, false}
	GhostWhite      = Color{0xF8, 0xF8, 0xFF, 255, false}
	LightCoral      = Color{0xF0, 0x80, 0x80, 255, false}
	SteelBlue       = Color{0x46, 0x82, 0xB4, 255, false}
	MediumSlateBlue = Color{0x7B, 0x68, 0xEE, 255, false}
	AntiqueWhite    = Color{0xFA, 0xEB, 0xD7, 255, false}
	BurlyWood       = Color{0xDE, 0xB8, 0x87, 255, false}
	DarkSeaGreen    = Color{0x8F, 0xBC, 0x8F, 255, false}
	HoneyDew        = Color{0xF0, 0xFF, 0xF0, 255, false}
	Aqua            = Color{0x00, 0xFF, 0xFF, 255, false}
	LemonChiffon    = Color{0xFF, 0xFA, 0xCD, 255, false}
	Indigo          = Color{0x4B, 0x00, 0x82, 255, false}
	Teal            = Color{0x00, 0x80, 0x80, 255, false}
	IndianRed       = Color{0xCD, 0x5C, 0x5C, 255, false}
	Orchid          = Color{0xDA, 0x70, 0xD6, 255, false}
	DarkOrchid      = Color{0x99, 0x32, 0xCC, 255, false}
	DimGrey         = Color{0x69, 0x69, 0x69, 255, false}
	Silver          = Color{0xC0, 0xC0, 0xC0, 255, false}
	Orange          = Color{0xFF, 0xA5, 0x00, 255, false}
	MediumTurquoise = Color{0x48, 0xD1, 0xCC, 255, false}
	LightYellow     = Color{0xFF, 0xFF, 0xE0, 255, false}
	PapayaWhip      = Color{0xFF, 0xEF, 0xD5, 255, false}
	DimGray         = Color{0x69, 0x69, 0x69, 255, false}
	Gainsboro       = Color{0xDC, 0xDC, 0xDC, 255, false}
	PeachPuff       = Color{0xFF, 0xDA, 0xB9, 255, false}
	MediumPurple    = Color{0x93, 0x70, 0xDB, 255, false}
	Navy            = Color{0x00, 0x00, 0x80, 255, false}
	LimeGreen       = Color{0x32, 0xCD, 0x32, 255, false}
	Green           = Color{0x00, 0x80, 0x00, 255, false}
	FloralWhite     = Color{0xFF, 0xFA, 0xF0, 255, false}
	DarkTurquoise   = Color{0x00, 0xCE, 0xD1, 255, false}
	NavajoWhite     = Color{0xFF, 0xDE, 0xAD, 255, false}
	CadetBlue       = Color{0x5F, 0x9E, 0xA0, 255, false}
	Ivory           = Color{0xFF, 0xFF, 0xF0, 255, false}
	LavenderBlush   = Color{0xFF, 0xF0, 0xF5, 255, false}
)

// AsRGBString is used by the various wrappers to return a pointer
// to a string containing a six digit hex RGB value.
func (_c Color) AsRGBString() *string {
	return _a.Stringf("\u0025\u0030\u0032x\u0025\u0030\u0032\u0078\u0025\u0030\u0032\u0078", _c._e, _c._dd, _c._gf)
}

var (
	PaleVioletRed  = Color{0xDB, 0x70, 0x93, 255, false}
	LightGray      = Color{0xD3, 0xD3, 0xD3, 255, false}
	Magenta        = Color{0xFF, 0x00, 0xFF, 255, false}
	DarkOliveGreen = Color{0x55, 0x6B, 0x2F, 255, false}
	Chartreuse     = Color{0x7F, 0xFF, 0x00, 255, false}
	LightSlateGrey = Color{0x77, 0x88, 0x99, 255, false}
	LightSalmon    = Color{0xFF, 0xA0, 0x7A, 255, false}
	DarkKhaki      = Color{0xBD, 0xB7, 0x6B, 255, false}
	DarkSalmon     = Color{0xE9, 0x96, 0x7A, 255, false}
	LightPink      = Color{0xFF, 0xB6, 0xC1, 255, false}
	Chocolate      = Color{0xD2, 0x69, 0x1E, 255, false}
)
