package main

import (
	"net/url"
	"strings"
)

type IconAsset struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	DataURL  string `json:"dataUrl"`
}

type RidgeItem struct {
	ID      string `json:"id"`
	IconID  string `json:"iconId"`
	Name    string `json:"name"`
	DataURL string `json:"dataUrl,omitempty"`
	Side    string `json:"side"` // left | center | right
	Size    int    `json:"size"`
	Anim    string `json:"anim"` // bob | bob-slow | float | spin | none
}

type UploadedIcon struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	DataURL string `json:"dataUrl"`
}

type ThemeColors struct {
	Background        string `json:"background"`
	Sidebar           string `json:"sidebar"`
	Shell             string `json:"shell"`
	Composer          string `json:"composer"`
	Foreground        string `json:"foreground"`
	MutedForeground   string `json:"mutedForeground"`
	Primary           string `json:"primary"`
	PrimaryForeground string `json:"primaryForeground"`
	Border            string `json:"border"`
	CardEdge          string `json:"cardEdge"`
	UserBubble        string `json:"userBubble"`
	UserBubbleBorder  string `json:"userBubbleBorder"`
	NewConvBg         string `json:"newConvBg"`
	NewConvBorder     string `json:"newConvBorder"`
	ActiveRowBg       string `json:"activeRowBg"`
	CodeBg            string `json:"codeBg"`
	BeamColorA        string `json:"beamColorA"`
	BeamColorB        string `json:"beamColorB"`
	BeamColorC        string `json:"beamColorC"`
}

type ThemeBorders struct {
	ActiveRowStyle  string  `json:"activeRowStyle"` // rainbow | team-beam | neon | solid | none
	ActiveRowAnim   string  `json:"activeRowAnim"`  // spin | comet | wave | pulse | static
	ActiveRowWidth  float64 `json:"activeRowWidth"`
	ActiveRowRadius int     `json:"activeRowRadius"`
	ComposerStyle   string  `json:"composerStyle"` // glow | rainbow | team-beam | glass | solid | none
	ComposerAnim    string  `json:"composerAnim"`  // static | spin | comet | wave | pulse
	ComposerWidth   float64 `json:"composerWidth"`
	ComposerRadius  int     `json:"composerRadius"`
	NewConvStyle    string  `json:"newConvStyle"` // default | rainbow | team-beam | neon
	CardRadius      int     `json:"cardRadius"`
	CardBorderWidth float64 `json:"cardBorderWidth"`
	CardGap         int     `json:"cardGap"`
	SidebarDivider  bool    `json:"sidebarDivider"`
	AnimateBorders  bool    `json:"animateBorders"`
	AnimationSpeed  float64 `json:"animationSpeed"`
}

type ThemeEffects struct {
	HolidaySnow      string  `json:"holidaySnow"` // hide | default | tint
	HolidayHue       int     `json:"holidayHue"`
	ComposerRidge    string  `json:"composerRidge"`    // custom | minimal-snow | none
	RidgeSnowBank    bool    `json:"ridgeSnowBank"`    // show/hide the line under ridge icons
	RidgeLineStyle   string  `json:"ridgeLineStyle"`   // frost | rainbow | team | neon | grass | custom
	RidgeLineColor   string  `json:"ridgeLineColor"`   // custom hex when ridgeLineStyle == "custom"
	RidgeLineHeight  int     `json:"ridgeLineHeight"`  // 1 - 8 px
	RidgeLineAnim    string  `json:"ridgeLineAnim"`    // static | wave | pulse
	AmbientParticles string  `json:"ambientParticles"` // css-stars | snow | fireflies | sakura | confetti | matrix | bubbles | embers | shooting-stars | none
	AmbientTopGlow   bool    `json:"ambientTopGlow"`   // soft top radial glow in chat canvas
	RowHoverSlide    bool    `json:"rowHoverSlide"`    // subtle 3px slide on sidebar row hover
	SidebarAutoDim   bool    `json:"sidebarAutoDim"`   // dim sidebar when not hovered for focus
	SendBtnGlow      bool    `json:"sendBtnGlow"`      // glowing accent send/action button in composer
	ShowTitleClock   bool    `json:"showTitleClock"`   // sleek minimal clock badge in titlebar
	GlowIntensity    float64 `json:"glowIntensity"`    // 0.0 - 2.0
	GlassBlur        int     `json:"glassBlur"`        // default 0 (zero readback lag)
	LiteMode         bool    `json:"liteMode"`         // disables all animations & particles
}

type ThemeNavigator struct {
	Visibility  string `json:"visibility"`  // always | hover | hidden
	Shape       string `json:"shape"`       // dot | dash | square | diamond | pill-v
	Size        int    `json:"size"`        // 4 - 10 px
	DotColor    string `json:"dotColor"`    // inactive dot color
	ActiveColor string `json:"activeColor"` // active/hovered dot color
	Glow        bool   `json:"glow"`        // neon glow on dots
	Rainbow     bool   `json:"rainbow"`     // rainbow gradient dots
}

type ThemeTitlebar struct {
	Style        string `json:"style"`        // default | pill | gradient | underline
	ProjectColor string `json:"projectColor"` // color of project breadcrumb
	TitleColor   string `json:"titleColor"`   // color of conversation title breadcrumb
	FontSize     int    `json:"fontSize"`     // 12 - 18 px
	FontWeight   int    `json:"fontWeight"`   // 400 | 500 | 600 | 700
}

type FavoriteItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Color string `json:"color"` // custom color per favorite conversation
	Label string `json:"label"` // e.g. "PROD", "MAIN", "WORK"
	Icon  string `json:"icon"`  // e.g. "★", "🔥", "⚠️", "💎", "⚡", "🛡️", "❤️"
}

type ThemeFavorites struct {
	Enabled       bool                    `json:"enabled"`
	ShowStarOnRow bool                    `json:"showStarOnRow"` // quick star toggle on every sidebar row
	DefaultColor  string                  `json:"defaultColor"`  // default highlight color for favorites
	DefaultIcon   string                  `json:"defaultIcon"`   // default star/emoji
	RowStyle      string                  `json:"rowStyle"`      // border | left-bar | tint | glow
	GuardComposer bool                    `json:"guardComposer"` // tint composer border + pill to avoid mistyping
	GuardFrame    bool                    `json:"guardFrame"`    // tint main chat card border when in a favorite
	GuardTitlebar bool                    `json:"guardTitlebar"` // show prominent badge in top titlebar
	Items         map[string]FavoriteItem `json:"items"`
}

type ThemeLayout struct {
	FontFamily        string `json:"fontFamily"`        // default | inter | mono | system | serif | custom
	CustomFontName    string `json:"customFontName"`    // when fontFamily == "custom"
	FontSize          int    `json:"fontSize"`          // 13 - 19 px
	SidebarFontSize   int    `json:"sidebarFontSize"`   // 11 - 16 px
	SidebarDensity    string `json:"sidebarDensity"`    // compact | normal | spacious
	ConversationWidth int    `json:"conversationWidth"` // 48 - 96 rem (96 = full width)
	BubbleRadius      int    `json:"bubbleRadius"`      // 8 - 26 px
	BubbleStyle       string `json:"bubbleStyle"`       // theme | tinted | outline
	CodeRadius        int    `json:"codeRadius"`        // 4 - 18 px
}

type ThemeIcons struct {
	BrandMode           string         `json:"brandMode"` // default | replace | badge
	BrandIconID         string         `json:"brandIconId"`
	BrandCustomDataURL  string         `json:"brandCustomDataUrl"`
	RidgeItems          []RidgeItem    `json:"ridgeItems"`
	WatermarkEnabled    bool           `json:"watermarkEnabled"`
	WatermarkIconID     string         `json:"watermarkIconId"`
	WatermarkCustomData string         `json:"watermarkCustomDataUrl"`
	WatermarkMode       string         `json:"watermarkMode"` // watermark | wallpaper
	WatermarkOpacity    float64        `json:"watermarkOpacity"`
	WatermarkSize       int            `json:"watermarkSize"`
	ActiveRowIcon       bool           `json:"activeRowIcon"`
	UploadedIcons       []UploadedIcon `json:"uploadedIcons"`
}

type ThemeUI struct {
	ShowQuickFab bool `json:"showQuickFab"`
}

type ThemeState struct {
	Enabled   bool           `json:"enabled"`
	PresetID  string         `json:"presetId"`
	Mode      string         `json:"mode"`
	Colors    ThemeColors    `json:"colors"`
	Borders   ThemeBorders   `json:"borders"`
	Effects   ThemeEffects   `json:"effects"`
	Layout    ThemeLayout    `json:"layout"`
	Navigator ThemeNavigator `json:"navigator"`
	Titlebar  ThemeTitlebar  `json:"titlebar"`
	Favorites ThemeFavorites `json:"favorites"`
	Icons     ThemeIcons     `json:"icons"`
	UI        ThemeUI        `json:"ui"`
	CustomCSS string         `json:"customCss"`
}

type Preset struct {
	ID    string     `json:"id"`
	Name  string     `json:"name"`
	Badge string     `json:"badge"`
	State ThemeState `json:"state"`
}

func svgURI(svg string) string {
	clean := strings.Join(strings.Fields(svg), " ")
	return "data:image/svg+xml;utf8," + url.PathEscape(clean)
}

var BuiltinIcons = map[string]IconAsset{
	"none": {ID: "none", Name: "Không", Category: "basic", DataURL: ""},
	"pixel-house": {
		ID: "pixel-house", Name: "Nhà Pixel", Category: "companion",
		DataURL: svgURI(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 15" shape-rendering="crispEdges"><rect x="6" y="1" width="4" height="2" fill="#ef4444"/><rect x="4" y="3" width="8" height="2" fill="#ef4444"/><rect x="2" y="5" width="12" height="2" fill="#dc2626"/><rect x="11" y="2" width="2" height="3" fill="#94a3b8"/><rect x="3" y="7" width="10" height="7" fill="#fef3c7"/><rect x="6" y="10" width="3" height="4" fill="#92400e"/><rect x="10" y="9" width="2" height="2" fill="#38bdf8"/><rect x="2" y="5" width="12" height="1" fill="#f8fafc"/></svg>`),
	},
	"pixel-tree": {
		ID: "pixel-tree", Name: "Cây thông", Category: "companion",
		DataURL: svgURI(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 12 16" shape-rendering="crispEdges"><rect x="5" y="1" width="2" height="2" fill="#4ade80"/><rect x="4" y="3" width="4" height="2" fill="#22c55e"/><rect x="3" y="5" width="6" height="3" fill="#16a34a"/><rect x="2" y="8" width="8" height="3" fill="#15803d"/><rect x="5" y="11" width="2" height="4" fill="#78350f"/><rect x="4" y="4" width="1" height="1" fill="#facc15"/><rect x="7" y="7" width="1" height="1" fill="#f43f5e"/></svg>`),
	},
	"pixel-cat": {
		ID: "pixel-cat", Name: "Mèo Pixel", Category: "companion",
		DataURL: svgURI(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" shape-rendering="crispEdges"><rect x="3" y="3" width="2" height="2" fill="#f59e0b"/><rect x="11" y="3" width="2" height="2" fill="#f59e0b"/><rect x="3" y="5" width="10" height="6" fill="#fbbf24"/><rect x="2" y="7" width="12" height="3" fill="#fbbf24"/><rect x="5" y="7" width="2" height="2" fill="#1e293b"/><rect x="9" y="7" width="2" height="2" fill="#1e293b"/><rect x="7" y="9" width="2" height="1" fill="#f43f5e"/><rect x="4" y="11" width="8" height="3" fill="#f59e0b"/></svg>`),
	},
	"pixel-slime": {
		ID: "pixel-slime", Name: "Slime", Category: "companion",
		DataURL: svgURI(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" shape-rendering="crispEdges"><rect x="5" y="4" width="6" height="2" fill="#4ade80"/><rect x="3" y="6" width="10" height="6" fill="#22c55e"/><rect x="2" y="8" width="12" height="4" fill="#22c55e"/><rect x="4" y="12" width="8" height="2" fill="#16a34a"/><rect x="5" y="8" width="2" height="2" fill="#0f172a"/><rect x="9" y="8" width="2" height="2" fill="#0f172a"/><rect x="5" y="8" width="1" height="1" fill="#ffffff"/><rect x="9" y="8" width="1" height="1" fill="#ffffff"/></svg>`),
	},
	"pixel-fox": {
		ID: "pixel-fox", Name: "Cáo Pixel", Category: "companion",
		DataURL: svgURI(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" shape-rendering="crispEdges"><rect x="3" y="2" width="2" height="3" fill="#a855f7"/><rect x="11" y="2" width="2" height="3" fill="#a855f7"/><rect x="3" y="5" width="10" height="6" fill="#c084fc"/><rect x="5" y="7" width="2" height="2" fill="#0f172a"/><rect x="9" y="7" width="2" height="2" fill="#0f172a"/><rect x="6" y="9" width="4" height="2" fill="#f8fafc"/><rect x="4" y="11" width="8" height="3" fill="#9333ea"/></svg>`),
	},
	"pixel-penguin": {
		ID: "pixel-penguin", Name: "Cánh cụt", Category: "companion",
		DataURL: svgURI(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" shape-rendering="crispEdges"><rect x="5" y="3" width="6" height="2" fill="#38bdf8"/><rect x="4" y="5" width="8" height="8" fill="#0284c7"/><rect x="5" y="7" width="6" height="5" fill="#f8fafc"/><rect x="5" y="6" width="1" height="1" fill="#0f172a"/><rect x="10" y="6" width="1" height="1" fill="#0f172a"/><rect x="7" y="7" width="2" height="1" fill="#f59e0b"/></svg>`),
	},
	"football": {
		ID: "football", Name: "Bóng đá", Category: "football",
		DataURL: svgURI(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><circle cx="32" cy="32" r="29" fill="#f8fafc" stroke="#1e293b" stroke-width="3.5"/><polygon points="32,18 44,27 39,41 25,41 20,27" fill="#1e293b"/><path d="M32 3v15M44 27l14-5M39 41l10 13M25 41L15 54M20 27L6 22" stroke="#1e293b" stroke-width="2.5"/><polygon points="32,3 24,8 40,8" fill="#1e293b"/></svg>`),
	},
	"trophy": {
		ID: "trophy", Name: "Cúp vô địch", Category: "football",
		DataURL: svgURI(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><path d="M18 10h28v14c0 9-6 16-14 16s-14-7-14-16V10z" fill="#fbbf24" stroke="#b45309" stroke-width="2.5"/><path d="M18 14h-8c0 9 3 14 8 15M46 14h8c0 9-3 14-8 15" fill="none" stroke="#f59e0b" stroke-width="3.5"/><rect x="28" y="40" width="8" height="10" fill="#d97706"/><rect x="20" y="50" width="24" height="6" rx="2" fill="#b45309"/><polygon points="32,16 34,22 40,22 35,25 37,31 32,27 27,31 29,25 24,22 30,22" fill="#fef3c7"/></svg>`),
	},
	"crest-red": {
		ID: "crest-red", Name: "Quỷ Đỏ", Category: "football",
		DataURL: svgURI(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><path d="M32 4L54 12v18c0 15.5-9.5 25.5-22 30C19.5 55.5 10 45.5 10 30V12L32 4z" fill="#da291c" stroke="#fbe122" stroke-width="3.5"/><path d="M32 10L48 16v14c0 11.5-6.8 19.2-16 23-9.2-3.8-16-11.5-16-23V16l16-6z" fill="#b91c1c"/><path d="M23 22l4 6h10l4-6 2 10-11 13-11-13 2-10z" fill="#fbe122"/><circle cx="32" cy="23" r="4" fill="#fbe122"/></svg>`),
	},
	"crest-blue": {
		ID: "crest-blue", Name: "Sư Tử Xanh", Category: "football",
		DataURL: svgURI(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><circle cx="32" cy="32" r="28" fill="#034694" stroke="#ffffff" stroke-width="3"/><circle cx="32" cy="32" r="21" fill="#ffffff" stroke="#dba111" stroke-width="2.5"/><circle cx="32" cy="32" r="15" fill="#034694"/><polygon points="32,20 35,28 43,28 37,33 39,41 32,36 25,41 27,33 21,28 29,28" fill="#dba111"/></svg>`),
	},
	"crest-blaugrana": {
		ID: "crest-blaugrana", Name: "Blaugrana", Category: "football",
		DataURL: svgURI(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><defs><clipPath id="s"><path d="M12 10h40v22c0 14-9 22-20 27C21 54 12 46 12 32V10z"/></clipPath></defs><g clip-path="url(#s)"><rect x="12" y="10" width="20" height="20" fill="#ffffff"/><rect x="20" y="10" width="4" height="20" fill="#da291c"/><rect x="12" y="18" width="20" height="4" fill="#da291c"/><rect x="32" y="10" width="20" height="20" fill="#edbb00"/><rect x="36" y="10" width="3" height="20" fill="#da291c"/><rect x="43" y="10" width="3" height="20" fill="#da291c"/><rect x="12" y="30" width="40" height="6" fill="#edbb00"/><rect x="12" y="36" width="8" height="24" fill="#004d98"/><rect x="20" y="36" width="8" height="24" fill="#a50044"/><rect x="28" y="36" width="8" height="24" fill="#004d98"/><rect x="36" y="36" width="8" height="24" fill="#a50044"/><rect x="44" y="36" width="8" height="24" fill="#004d98"/></g><path d="M12 10h40v22c0 14-9 22-20 27C21 54 12 46 12 32V10z" fill="none" stroke="#edbb00" stroke-width="3"/><circle cx="32" cy="46" r="5" fill="#edbb00" stroke="#1e293b" stroke-width="1.5"/></svg>`),
	},
	"crest-royal": {
		ID: "crest-royal", Name: "Hoàng Gia", Category: "football",
		DataURL: svgURI(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><path d="M20 18l5-8 7 6 7-6 5 8z" fill="#d4af37" stroke="#92400e" stroke-width="1.5"/><circle cx="32" cy="39" r="20" fill="#ffffff" stroke="#d4af37" stroke-width="3.5"/><path d="M18 25L46 53" stroke="#2563eb" stroke-width="7"/><circle cx="32" cy="39" r="17" fill="none" stroke="#d4af37" stroke-width="2"/><text x="32" y="45" text-anchor="middle" font-family="Georgia,serif" font-weight="bold" font-size="16" fill="#92400e">RM</text></svg>`),
	},
	"crest-gunners": {
		ID: "crest-gunners", Name: "Pháo Thủ", Category: "football",
		DataURL: svgURI(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><path d="M32 5L53 13v19c0 14-9 23-21 27C20 55 11 46 11 32V13L32 5z" fill="#ef0107" stroke="#ffffff" stroke-width="3"/><path d="M32 5L53 13v19c0 14-9 23-21 27V5z" fill="#db0007"/><path d="M32 5L53 13v19c0 14-9 23-21 27C20 55 11 46 11 32V13L32 5z" fill="none" stroke="#9c824a" stroke-width="2.5"/><rect x="20" y="29" width="24" height="7" rx="3.5" fill="#9c824a"/><circle cx="27" cy="39" r="5" fill="none" stroke="#ffffff" stroke-width="2.5"/></svg>`),
	},
	"vietnam-star": {
		ID: "vietnam-star", Name: "Sao Vàng", Category: "football",
		DataURL: svgURI(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><circle cx="32" cy="32" r="28" fill="#da251d" stroke="#ffcd00" stroke-width="3"/><polygon points="32,12 37.5,26.5 53,27 40.5,36.5 45,51 32,42.5 19,51 23.5,36.5 11,27 26.5,26.5" fill="#ffcd00"/></svg>`),
	},
}

func DefaultVillageRidge() []RidgeItem {
	return []RidgeItem{
		{ID: "v-house", IconID: "pixel-house", Name: "Nhà Pixel", Side: "left", Size: 25, Anim: "none"},
		{ID: "v-tree1", IconID: "pixel-tree", Name: "Cây thông", Side: "left", Size: 24, Anim: "none"},
		{ID: "v-cat", IconID: "pixel-cat", Name: "Mèo Pixel", Side: "left", Size: 20, Anim: "bob"},
		{ID: "v-slime", IconID: "pixel-slime", Name: "Slime", Side: "left", Size: 20, Anim: "bob-slow"},
		{ID: "v-fox", IconID: "pixel-fox", Name: "Cáo Pixel", Side: "right", Size: 20, Anim: "bob-slow"},
		{ID: "v-tree2", IconID: "pixel-tree", Name: "Cây thông", Side: "right", Size: 24, Anim: "none"},
		{ID: "v-peng", IconID: "pixel-penguin", Name: "Cánh cụt", Side: "right", Size: 20, Anim: "bob"},
	}
}

func ClubMatchRidge(crestID, crestName string) []RidgeItem {
	return []RidgeItem{
		{ID: "c-crest-l", IconID: crestID, Name: crestName, Side: "left", Size: 26, Anim: "bob"},
		{ID: "c-ball", IconID: "football", Name: "Bóng đá", Side: "left", Size: 22, Anim: "spin"},
		{ID: "c-trophy", IconID: "trophy", Name: "Cúp vô địch", Side: "right", Size: 25, Anim: "float"},
		{ID: "c-crest-r", IconID: crestID, Name: crestName, Side: "right", Size: 26, Anim: "bob"},
	}
}

func DefaultState() ThemeState {
	return ThemeState{
		Enabled:  true,
		PresetID: "midnight-companions",
		Mode:     "dark",
		Colors: ThemeColors{
			Background:        "#232634",
			Sidebar:           "#292c3c",
			Shell:             "#1e202c",
			Composer:          "#2c3042",
			Foreground:        "#e4e8f5",
			MutedForeground:   "#949bb3",
			Primary:           "#8caaee",
			PrimaryForeground: "#141722",
			Border:            "#3b4057",
			CardEdge:          "#444a66",
			UserBubble:        "#31364b",
			UserBubbleBorder:  "#4a5272",
			NewConvBg:         "#33384d",
			NewConvBorder:     "#4b5270",
			ActiveRowBg:       "#32374d",
			CodeBg:            "#1b1e2b",
			BeamColorA:        "#ff5f6d",
			BeamColorB:        "#ffc371",
			BeamColorC:        "#38ef7d",
		},
		Borders: ThemeBorders{
			ActiveRowStyle:  "rainbow",
			ActiveRowAnim:   "spin",
			ActiveRowWidth:  2,
			ActiveRowRadius: 10,
			ComposerStyle:   "glow",
			ComposerAnim:    "static",
			ComposerWidth:   1.5,
			ComposerRadius:  18,
			NewConvStyle:    "default",
			CardRadius:      14,
			CardBorderWidth: 1,
			CardGap:         8,
			SidebarDivider:  true,
			AnimateBorders:  true,
			AnimationSpeed:  3.5,
		},
		Effects: ThemeEffects{
			HolidaySnow:      "hide",
			HolidayHue:       0,
			ComposerRidge:    "custom",
			RidgeSnowBank:    true,
			RidgeLineStyle:   "frost",
			RidgeLineColor:   "#8caaee",
			RidgeLineHeight:  3,
			RidgeLineAnim:    "static",
			AmbientParticles: "css-stars",
			AmbientTopGlow:   false,
			RowHoverSlide:    true,
			SidebarAutoDim:   false,
			SendBtnGlow:      true,
			ShowTitleClock:   false,
			GlowIntensity:    1.0,
			GlassBlur:        0,
			LiteMode:         false,
		},
		Navigator: ThemeNavigator{
			Visibility:  "always",
			Shape:       "dot",
			Size:        6,
			DotColor:    "#64748b",
			ActiveColor: "#8caaee",
			Glow:        true,
			Rainbow:     false,
		},
		Titlebar: ThemeTitlebar{
			Style:        "default",
			ProjectColor: "#949bb3",
			TitleColor:   "#e4e8f5",
			FontSize:     14,
			FontWeight:   500,
		},
		Favorites: ThemeFavorites{
			Enabled:       true,
			ShowStarOnRow: true,
			DefaultColor:  "#f59e0b",
			DefaultIcon:   "★",
			RowStyle:      "left-bar",
			GuardComposer: true,
			GuardFrame:    true,
			GuardTitlebar: true,
			Items:         map[string]FavoriteItem{},
		},
		Layout: ThemeLayout{
			FontFamily:        "default",
			CustomFontName:    "",
			FontSize:          16,
			SidebarFontSize:   13,
			SidebarDensity:    "normal",
			ConversationWidth: 60,
			BubbleRadius:      18,
			BubbleStyle:       "theme",
			CodeRadius:        10,
		},
		Icons: ThemeIcons{
			BrandMode:        "badge",
			BrandIconID:      "none",
			RidgeItems:       DefaultVillageRidge(),
			WatermarkEnabled: false,
			WatermarkIconID:  "none",
			WatermarkMode:    "watermark",
			WatermarkOpacity: 0.07,
			WatermarkSize:    220,
			ActiveRowIcon:    false,
			UploadedIcons:    []UploadedIcon{},
		},
		UI: ThemeUI{
			ShowQuickFab: true,
		},
		CustomCSS: "",
	}
}

func BuildPresets() []Preset {
	base := DefaultState()

	chelsea := DefaultState()
	chelsea.PresetID = "chelsea-blue"
	chelsea.Colors = ThemeColors{
		Background: "#0f172a", Sidebar: "#13203d", Shell: "#0b1121", Composer: "#172547",
		Foreground: "#eff6ff", MutedForeground: "#93b4e0", Primary: "#3b82f6", PrimaryForeground: "#ffffff",
		Border: "#233a6b", CardEdge: "#2d4c8c", UserBubble: "#1b2e59", UserBubbleBorder: "#3b82f6",
		NewConvBg: "#1a2d57", NewConvBorder: "#3b82f6", ActiveRowBg: "#1d3566", CodeBg: "#0a1120",
		BeamColorA: "#034694", BeamColorB: "#38bdf8", BeamColorC: "#dba111",
	}
	chelsea.Borders.ActiveRowStyle = "team-beam"
	chelsea.Borders.ActiveRowAnim = "comet"
	chelsea.Borders.ComposerStyle = "team-beam"
	chelsea.Borders.ComposerAnim = "wave"
	chelsea.Borders.ComposerWidth = 1.5
	chelsea.Effects.AmbientTopGlow = true
	chelsea.Effects.RidgeSnowBank = false
	chelsea.Icons.BrandMode = "replace"
	chelsea.Icons.BrandIconID = "crest-blue"
	chelsea.Icons.RidgeItems = ClubMatchRidge("crest-blue", "Sư Tử Xanh")
	chelsea.Icons.WatermarkEnabled = true
	chelsea.Icons.WatermarkIconID = "crest-blue"
	chelsea.Icons.WatermarkOpacity = 0.06
	chelsea.Icons.ActiveRowIcon = true

	redDevils := DefaultState()
	redDevils.PresetID = "red-devils"
	redDevils.Colors = ThemeColors{
		Background: "#151115", Sidebar: "#1c1418", Shell: "#110d10", Composer: "#23191e",
		Foreground: "#f5ecee", MutedForeground: "#a89298", Primary: "#e11d48", PrimaryForeground: "#ffffff",
		Border: "#3d232b", CardEdge: "#592834", UserBubble: "#2c1b22", UserBubbleBorder: "#7a2a3b",
		NewConvBg: "#2e1a21", NewConvBorder: "#da291c", ActiveRowBg: "#311921", CodeBg: "#120c10",
		BeamColorA: "#da291c", BeamColorB: "#fbe122", BeamColorC: "#ff4d6d",
	}
	redDevils.Borders.ActiveRowStyle = "team-beam"
	redDevils.Borders.ActiveRowAnim = "comet"
	redDevils.Borders.ComposerStyle = "team-beam"
	redDevils.Borders.ComposerAnim = "wave"
	redDevils.Borders.ComposerWidth = 1.5
	redDevils.Effects.AmbientTopGlow = true
	redDevils.Effects.RidgeSnowBank = false
	redDevils.Icons.BrandMode = "replace"
	redDevils.Icons.BrandIconID = "crest-red"
	redDevils.Icons.RidgeItems = ClubMatchRidge("crest-red", "Quỷ Đỏ")
	redDevils.Icons.WatermarkEnabled = true
	redDevils.Icons.WatermarkIconID = "crest-red"
	redDevils.Icons.WatermarkOpacity = 0.06
	redDevils.Icons.ActiveRowIcon = true

	blaugrana := DefaultState()
	blaugrana.PresetID = "blaugrana"
	blaugrana.Colors = ThemeColors{
		Background: "#111629", Sidebar: "#161d36", Shell: "#0d1121", Composer: "#1b2342",
		Foreground: "#eef2ff", MutedForeground: "#92a0c7", Primary: "#edbb00", PrimaryForeground: "#111629",
		Border: "#2a355c", CardEdge: "#39487a", UserBubble: "#222c52", UserBubbleBorder: "#a50044",
		NewConvBg: "#202a4d", NewConvBorder: "#004d98", ActiveRowBg: "#242e57", CodeBg: "#0c1020",
		BeamColorA: "#a50044", BeamColorB: "#004d98", BeamColorC: "#edbb00",
	}
	blaugrana.Borders.ActiveRowStyle = "team-beam"
	blaugrana.Borders.ActiveRowAnim = "spin"
	blaugrana.Borders.ComposerStyle = "team-beam"
	blaugrana.Borders.ComposerAnim = "wave"
	blaugrana.Borders.ComposerWidth = 1.5
	blaugrana.Effects.RidgeSnowBank = false
	blaugrana.Icons.BrandMode = "replace"
	blaugrana.Icons.BrandIconID = "crest-blaugrana"
	blaugrana.Icons.RidgeItems = ClubMatchRidge("crest-blaugrana", "Blaugrana")
	blaugrana.Icons.WatermarkEnabled = true
	blaugrana.Icons.WatermarkIconID = "crest-blaugrana"
	blaugrana.Icons.WatermarkOpacity = 0.06
	blaugrana.Icons.ActiveRowIcon = true

	royal := DefaultState()
	royal.PresetID = "royal-madrid"
	royal.Mode = "light"
	royal.Colors = ThemeColors{
		Background: "#faf9f5", Sidebar: "#f2efe7", Shell: "#ece8dd", Composer: "#ffffff",
		Foreground: "#171c2b", MutedForeground: "#666e85", Primary: "#1d4ed8", PrimaryForeground: "#ffffff",
		Border: "#dfd7c3", CardEdge: "#d4af37", UserBubble: "#eef3ff", UserBubbleBorder: "#bfd3ff",
		NewConvBg: "#ffffff", NewConvBorder: "#d4af37", ActiveRowBg: "#ffffff", CodeBg: "#f3f1ea",
		BeamColorA: "#d4af37", BeamColorB: "#2563eb", BeamColorC: "#f59e0b",
	}
	royal.Borders.ActiveRowStyle = "team-beam"
	royal.Borders.ActiveRowAnim = "spin"
	royal.Borders.ComposerStyle = "team-beam"
	royal.Effects.RidgeSnowBank = false
	royal.Effects.AmbientParticles = "none"
	royal.Icons.BrandMode = "replace"
	royal.Icons.BrandIconID = "crest-royal"
	royal.Icons.RidgeItems = ClubMatchRidge("crest-royal", "Hoàng Gia")
	royal.Icons.WatermarkEnabled = true
	royal.Icons.WatermarkIconID = "crest-royal"
	royal.Icons.WatermarkOpacity = 0.07
	royal.Icons.ActiveRowIcon = true

	cyber := DefaultState()
	cyber.PresetID = "cyber-neon"
	cyber.Colors = ThemeColors{
		Background: "#0d0f1a", Sidebar: "#121526", Shell: "#090b14", Composer: "#171b30",
		Foreground: "#e8f6ff", MutedForeground: "#7d8db5", Primary: "#00f5d4", PrimaryForeground: "#09121a",
		Border: "#252d4f", CardEdge: "#00f5d4", UserBubble: "#1c2240", UserBubbleBorder: "#ff2a85",
		NewConvBg: "#1a203b", NewConvBorder: "#00f5d4", ActiveRowBg: "#1c2342", CodeBg: "#080a12",
		BeamColorA: "#00f5d4", BeamColorB: "#ff2a85", BeamColorC: "#7c3aed",
	}
	cyber.Borders.ActiveRowStyle = "rainbow"
	cyber.Borders.ActiveRowAnim = "comet"
	cyber.Borders.ComposerStyle = "rainbow"
	cyber.Borders.ComposerAnim = "wave"
	cyber.Borders.NewConvStyle = "neon"
	cyber.Effects.AmbientTopGlow = true

	frost := DefaultState()
	frost.PresetID = "frost-crystal"
	frost.Mode = "light"
	frost.Colors = ThemeColors{
		Background: "#f4f9fd", Sidebar: "#e9f3fb", Shell: "#e1eef9", Composer: "#ffffff",
		Foreground: "#0f2236", MutedForeground: "#58728c", Primary: "#0284c7", PrimaryForeground: "#ffffff",
		Border: "#c5dff2", CardEdge: "#8ecae6", UserBubble: "#e6f4fe", UserBubbleBorder: "#9ad0f5",
		NewConvBg: "#ffffff", NewConvBorder: "#7dd3fc", ActiveRowBg: "#dff1fe", CodeBg: "#ebf4fb",
		BeamColorA: "#38bdf8", BeamColorB: "#818cf8", BeamColorC: "#22d3ee",
	}
	frost.Borders.ActiveRowStyle = "team-beam"
	frost.Borders.ActiveRowAnim = "spin"
	frost.Borders.ComposerStyle = "glass"
	frost.Effects.HolidaySnow = "default"
	frost.Effects.RidgeSnowBank = true

	original := DefaultState()
	original.Enabled = false
	original.PresetID = "original"
	original.Mode = "light"

	return []Preset{
		{ID: "midnight-companions", Name: "Đêm Cầu Vồng", Badge: "Tối • Xoay cầu vồng", State: base},
		{ID: "chelsea-blue", Name: "Sư Tử Xanh FC", Badge: "CLB • Xanh & Vàng", State: chelsea},
		{ID: "red-devils", Name: "Quỷ Đỏ FC", Badge: "CLB • Đỏ & Vàng", State: redDevils},
		{ID: "blaugrana", Name: "Blaugrana FC", Badge: "CLB • Đỏ & Xanh", State: blaugrana},
		{ID: "royal-madrid", Name: "Hoàng Gia Gold", Badge: "CLB • Trắng & Vàng", State: royal},
		{ID: "cyber-neon", Name: "Cyberpunk Neon", Badge: "Tối • Tia sáng Neon", State: cyber},
		{ID: "frost-crystal", Name: "Băng Tuyết", Badge: "Sáng • Mùa đông", State: frost},
		{ID: "original", Name: "Mặc định gốc", Badge: "Khôi phục nguyên bản", State: original},
	}
}

func ResolveIconURL(iconID, customDataURL string, uploaded []UploadedIcon) string {
	if strings.HasPrefix(customDataURL, "data:") {
		return customDataURL
	}
	if iconID == "" || iconID == "none" {
		return ""
	}
	if asset, ok := BuiltinIcons[iconID]; ok && asset.DataURL != "" {
		return asset.DataURL
	}
	for _, u := range uploaded {
		if u.ID == iconID && u.DataURL != "" {
			return u.DataURL
		}
	}
	return ""
}
