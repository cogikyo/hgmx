package palette

import (
	"fmt"
	"io"
	"maps"

	"github.com/alltom/oklab"
)

// === Models ==================================================================

type Hex string

func (h Hex) toOklch() *oklab.Oklch {
	c, err := HexToOklch(string(h))
	if err != nil {
		panic(err)
	}
	return &c
}

type Color string

const (
	Base     Color = "base"
	Surface  Color = "surface"
	Rose     Color = "rose"
	Berry    Color = "berry"
	Cherry   Color = "cherry"
	Ruby     Color = "ruby"
	Red      Color = "red"
	Coral    Color = "coral"
	Pumpkin  Color = "pumpkin"
	Orange   Color = "orange"
	Sun      Color = "sun"
	Gold     Color = "gold"
	Honey    Color = "honey"
	Yellow   Color = "yellow"
	Lemon    Color = "lemon"
	Acid     Color = "acid"
	Lime     Color = "lime"
	Spring   Color = "spring"
	Green    Color = "green"
	Emerald  Color = "emerald"
	Jade     Color = "jade"
	Forest   Color = "forest"
	Leaf     Color = "leaf"
	Teal     Color = "teal"
	Cyan     Color = "cyan"
	Aqua     Color = "aqua"
	Robin    Color = "robin"
	Azure    Color = "azure"
	Sky      Color = "sky"
	Blue     Color = "blue"
	Cobalt   Color = "cobalt"
	Sapphire Color = "sapphire"
	Indigo   Color = "indigo"
	Lavender Color = "lavender"
	Purple   Color = "purple"
	Violet   Color = "violet"
	Pink     Color = "pink"
	Magenta  Color = "magenta"
	Brick    Color = "brick"
	Rust     Color = "rust"
	Beige    Color = "beige"
	Olive    Color = "olive"
	Moss     Color = "moss"
	Zinc     Color = "zinc"
	Gray     Color = "gray"
	Slate    Color = "slate"
	Stone    Color = "stone"
	Ash      Color = "ash"
	White    Color = "white"
	Black    Color = "black"
)

type Colors map[Color]Hex

type Details struct {
	oklab.Oklch
	RL float64
	CR float64
}

type ColorDetails struct {
	Color  Color
	Base   oklab.Oklch
	Shades map[int]Details
}

type Palette map[Color]*ColorDetails

type Motif string

const (
	// Signaling
	Info    Motif = "info"
	Success Motif = "success"
	Warning Motif = "warning"
	Error   Motif = "error"

	// Branding
	Primary Motif = "primary"
	Subtle  Motif = "secondary"
	Accent  Motif = "accent"

	// Dimensions
	Positive Motif = "positive"
	Negative Motif = "negative"
	True     Motif = "true"
	False    Motif = "false"
	In       Motif = "in"
	Out      Motif = "out"

	// Actions
	Change Motif = "change"
	Link   Motif = "link"
	Delete Motif = "delete"
)

type Pair struct {
	Alpha Color
	Beta  Color
}

type Mappings map[Motif]Pair

// === Globals =================================================================

var shadesMap = map[int]int{50: 0, 100: 1, 200: 2, 300: 3, 400: 4, 500: 5, 600: 6, 700: 7, 800: 8, 900: 9, 950: 10}
var Shades = []int{50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 950}

var Order = []Color{
	Base, Surface,
	Rose, Berry, Cherry, Ruby, Red, Coral,
	Pumpkin, Orange, Sun, Gold,
	Honey, Yellow, Lemon, Acid,
	Lime, Spring, Green, Emerald, Jade, Forest, Leaf,
	Teal, Cyan, Aqua,
	Robin, Azure, Sky, Blue,
	Cobalt, Sapphire, Indigo,
	Lavender, Purple, Violet,
	Pink, Magenta,
	Brick, Rust, Beige, Olive, Moss, Zinc, Gray, Slate, Stone, Ash,
	White, Black,
}

var colors = Colors{
	Base:     "",
	Surface:  "",
	Rose:     "#fc0086",
	Berry:    "#fd016f",
	Cherry:   "#ff0457",
	Ruby:     "#f9043a",
	Red:      "#fd181a",
	Coral:    "#fb3d03",
	Pumpkin:  "#fd5802",
	Orange:   "#ff7220",
	Sun:      "#ff9004",
	Gold:     "#fead05",
	Honey:    "#ffcc00",
	Yellow:   "#fddf00",
	Lemon:    "#ecec00",
	Acid:     "#cdf118",
	Lime:     "#aae801",
	Spring:   "#86e401",
	Green:    "#58d300",
	Emerald:  "#28c624",
	Jade:     "#01b947",
	Forest:   "#03bb65",
	Leaf:     "#01c37e",
	Teal:     "#0ed39a",
	Cyan:     "#00e7cb",
	Aqua:     "#02eeef",
	Robin:    "#07e3fe",
	Azure:    "#0acbff",
	Sky:      "#0aafff",
	Blue:     "#0184fe",
	Cobalt:   "#256eff",
	Sapphire: "#4158fa",
	Indigo:   "#5a4aff",
	Lavender: "#6e40ff",
	Purple:   "#972eff",
	Violet:   "#c602fe",
	Pink:     "#ea0aeb",
	Magenta:  "#fd01b9",
	Brick:    "#847e80",
	Rust:     "#847f7e",
	Beige:    "#82807c",
	Olive:    "#7f817c",
	Moss:     "#7d817e",
	Zinc:     "#7c8280",
	Gray:     "#7c8182",
	Slate:    "#7d8184",
	Stone:    "#7e8084",
	Ash:      "#817f84",
	White:    "#cfcfcf",
	Black:    "#0d0d0d",
}

var builtins = []struct {
	motif Motif
	pair  Pair
}{
	{Info, Pair{Alpha: Azure, Beta: Sky}},
	{Success, Pair{Alpha: Green, Beta: Emerald}},
	{Warning, Pair{Alpha: Yellow, Beta: Honey}},
	{Error, Pair{Alpha: Red, Beta: Ruby}},

	{Primary, Pair{Alpha: Blue, Beta: Cobalt}},
	{Subtle, Pair{Alpha: Slate, Beta: Stone}},
	{Accent, Pair{Alpha: Orange, Beta: Sun}},

	{Positive, Pair{Alpha: Coral, Beta: Pumpkin}},
	{Negative, Pair{Alpha: Sapphire, Beta: Indigo}},
	{True, Pair{Alpha: Aqua, Beta: Teal}},
	{False, Pair{Alpha: Pink, Beta: Rose}},
	{In, Pair{Alpha: Lavender, Beta: Violet}},
	{Out, Pair{Alpha: Honey, Beta: Lemon}},

	{Change, Pair{Alpha: Azure, Beta: Blue}},
	{Link, Pair{Alpha: Jade, Beta: Leaf}},
	{Delete, Pair{Alpha: Cherry, Beta: Ruby}},
}

var motifs, mappings = func() ([]Motif, Mappings) {
	order := make([]Motif, 0, len(builtins))
	m := make(Mappings, len(builtins))
	for _, b := range builtins {
		order = append(order, b.motif)
		m[b.motif] = b.pair
	}
	return order, m
}()

// DefaultMappings returns a copy of the built-in motif-to-hue pairs.
func DefaultMappings() Mappings {
	return maps.Clone(mappings)
}

// Shade maps a motif shade to the palette color and shade behind it.
// A listed shade such as 400 gives Alpha's 400, and 401 gives Beta's 400.
func (m Mappings) Shade(motif Motif, shade int) (Color, int, bool) {
	pair, ok := m[motif]
	if !ok {
		return "", 0, false
	}
	if _, ok := shadesMap[shade]; ok {
		return pair.Alpha, shade, true
	}
	if _, ok := shadesMap[shade-1]; ok {
		return pair.Beta, shade - 1, true
	}
	return "", 0, false
}

// === Handlers ================================================================

func Generate(seed string) (Palette, error) {
	seedOklch, err := HexToOklch(seed)
	if err != nil {
		return nil, err
	}

	p := make(Palette)
	for _, Color := range Order {
		oklch := seedOklch
		if Color != Base && Color != Surface {
			oklch = *colors[Color].toOklch()
		}
		details := &ColorDetails{Color: Color, Base: oklch, Shades: make(map[int]Details, len(Shades))}
		p[Color] = details

		switch Color {
		case Base:
			details.generateBg()
		case Surface:
			details.generateFg(p[Base].Shades[50].Oklch)
		case Brick, Rust, Olive, Moss, Zinc, Slate, Gray, Stone, Ash, Beige:
			details.generateGrey()
		case White, Black:
			details.generateBW(Color)
		default:
			details.generateColor()
		}
	}
	return p, nil
}

func (p *Palette) ToLua(w io.Writer) {
	bgColor := (*p)[Base].Shades[600].Oklch

	fmt.Fprintln(w, "return {")
	for _, code := range Order {
		colorDetails, ok := (*p)[code]
		if !ok {
			continue
		}
		fmt.Fprintf(w, "\n\t-- %s\n", string(code))
		for _, shadeKey := range Shades {
			shade, ok := colorDetails.Shades[shadeKey]
			if !ok {
				continue
			}
			hex := OklchToHex(&shade.Oklch)
			cr := ContrastRatio(bgColor, shade.Oklch)
			fmt.Fprintf(w, "\t%s_%d = \"%s\", -- CR: %.2f\n", string(code), shadeKey, hex, cr)
		}
	}
	fmt.Fprintln(w, "}")
}

func (p *Palette) ToCSS(w io.Writer) {
	fmt.Fprintln(w, ":root {")
	for _, code := range Order {
		colorDetails, ok := (*p)[code]
		if ok {
			colorDetails.ToCSS(w, code)
		}
	}
	fmt.Fprintln(w, "}")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "@theme {")
	for _, code := range Order {
		colorDetails, ok := (*p)[code]
		if ok {
			colorDetails.ToTheme(w, code)
		}
	}
	fmt.Fprintln(w, "")
	mappings.ToMotifs(w)
	fmt.Fprintln(w, "}")
}

func (c ColorDetails) ToCSS(w io.Writer, color Color) {
	for _, shadeKey := range Shades {
		shade, ok := c.Shades[shadeKey]
		if !ok {
			continue
		}
		css := OklchToString(&shade.Oklch)
		fmt.Fprintf(w, "  --%s-%d: %s;\n", string(color), shadeKey, css)
	}
	fmt.Fprintln(w, "")
}

func (c ColorDetails) ToTheme(w io.Writer, color Color) {
	for _, shadeKey := range Shades {
		_, ok := c.Shades[shadeKey]
		if !ok {
			continue
		}
		rootVar := fmt.Sprintf("var(--%s-%d)", string(color), shadeKey)
		fmt.Fprintf(w, "  --color-%s-%d: %s;\n", string(color), shadeKey, rootVar)
	}
	fmt.Fprintln(w, "")
}

func (m Mappings) ToMotifs(w io.Writer) {
	for _, motif := range motifs {
		pair, ok := m[motif]
		if !ok {
			continue
		}
		for _, shadeKey := range Shades {
			rootVar := fmt.Sprintf("var(--%s-%d)", pair.Alpha, shadeKey)
			fmt.Fprintf(w, "  --color-%s-%d: %s;\n", motif, shadeKey, rootVar)
		}
		fmt.Fprintln(w, "")
		for _, shadeKey := range Shades {
			rootVar := fmt.Sprintf("var(--%s-%d)", pair.Beta, shadeKey)
			fmt.Fprintf(w, "  --color-%s-%d: %s;\n", motif, shadeKey+1, rootVar)
		}
		fmt.Fprintln(w, "")
	}
}
