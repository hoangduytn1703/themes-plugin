package main

import (
	"fmt"
	"math"
	"regexp"
	"strings"
)

var safeColorRe = regexp.MustCompile(`^(#[0-9a-fA-F]{3,8}|rgba?\([^;{}]+\)|hsla?\([^;{}]+\)|oklch\([^;{}]+\)|color-mix\([^;{}]+\))$`)
var safeFontRe = regexp.MustCompile(`^[a-zA-Z0-9 _\-]+$`)

func safeColor(val, fallback string) string {
	t := strings.TrimSpace(val)
	if safeColorRe.MatchString(t) {
		return t
	}
	return fallback
}

func clampF(v, min, max, fallback float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fallback
	}
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func clampI(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func beamConic(style string, c ThemeColors) string {
	if style == "rainbow" {
		return "conic-gradient(#ff5e7e, #ff9a5a, #fde047, #2ee59d, #38bdf8, #a78bfa, #f472b6, #ff5e7e)"
	}
	a := safeColor(c.BeamColorA, "#ff5f6d")
	b := safeColor(c.BeamColorB, "#ffc371")
	cc := safeColor(c.BeamColorC, "#38ef7d")
	return fmt.Sprintf("conic-gradient(%s, %s, %s, %s)", a, b, cc, a)
}

func cometConic(style string, c ThemeColors, primary string) string {
	if style == "rainbow" {
		return "conic-gradient(transparent 0deg, transparent 190deg, #a78bfa 245deg, #38bdf8 285deg, #2ee59d 320deg, #fde047 345deg, #ffffff 356deg, transparent 360deg)"
	}
	a := safeColor(c.BeamColorA, primary)
	b := safeColor(c.BeamColorB, "#ffffff")
	cc := safeColor(c.BeamColorC, a)
	if style == "neon" || style == "solid" {
		return fmt.Sprintf("conic-gradient(transparent 0deg, transparent 210deg, %s 310deg, #ffffff 356deg, transparent 360deg)", primary)
	}
	return fmt.Sprintf("conic-gradient(transparent 0deg, transparent 195deg, %s 260deg, %s 315deg, %s 348deg, #ffffff 357deg, transparent 360deg)", a, cc, b)
}

func beamLinear(style string, c ThemeColors, primary string) string {
	if style == "rainbow" {
		return "linear-gradient(115deg, #ff5e7e, #ff9a5a, #fde047, #2ee59d, #38bdf8, #a78bfa, #f472b6)"
	}
	if style == "neon" || style == "solid" || style == "glow" {
		return fmt.Sprintf("linear-gradient(115deg, %s, color-mix(in srgb, %s 65%%, #ffffff), %s)", primary, primary, primary)
	}
	a := safeColor(c.BeamColorA, "#ff5f6d")
	b := safeColor(c.BeamColorB, "#ffc371")
	cc := safeColor(c.BeamColorC, "#38ef7d")
	return fmt.Sprintf("linear-gradient(115deg, %s, %s, %s)", a, b, cc)
}

func waveLinear(style string, c ThemeColors, primary string) string {
	if style == "rainbow" {
		return "linear-gradient(90deg, #ff5e7e, #ff9a5a, #fde047, #2ee59d, #38bdf8, #a78bfa, #f472b6, #ff5e7e, #ff9a5a, #fde047, #2ee59d, #38bdf8, #a78bfa, #f472b6, #ff5e7e)"
	}
	a := safeColor(c.BeamColorA, primary)
	b := safeColor(c.BeamColorB, "#ffc371")
	cc := safeColor(c.BeamColorC, "#38ef7d")
	if style == "neon" || style == "solid" || style == "glow" {
		return fmt.Sprintf("linear-gradient(90deg, %s, #ffffff, %s, #ffffff, %s)", primary, primary, primary)
	}
	return fmt.Sprintf("linear-gradient(90deg, %s, %s, %s, %s, %s, %s, %s)", a, b, cc, a, b, cc, a)
}

func buildRingCSS(selector, style, anim string, widthPx, speed float64, minSpinPx int, c ThemeColors, primary, border string, lite bool) string {
	if style == "none" || widthPx <= 0 {
		return ""
	}
	if anim == "" {
		anim = "static"
	}
	if lite {
		anim = "static"
	}

	var sb strings.Builder
	// GPU-composited ring overlay (spin / comet / wave / pulse)
	if anim == "spin" || anim == "comet" {
		grad := beamConic(style, c)
		if anim == "comet" {
			grad = cometConic(style, c, primary)
		}
		fmt.Fprintf(&sb, `
%s > .agy-tp-ring-clip {
  position: absolute !important;
  inset: 0 !important;
  padding: %.1fpx !important;
  border-radius: inherit !important;
  pointer-events: none !important;
  overflow: hidden !important;
  z-index: 4 !important;
  contain: layout paint !important;
  -webkit-mask: linear-gradient(#fff 0 0) content-box, linear-gradient(#fff 0 0) !important;
  -webkit-mask-composite: xor !important;
  mask: linear-gradient(#fff 0 0) content-box, linear-gradient(#fff 0 0) !important;
  mask-composite: exclude !important;
}
%s > .agy-tp-ring-clip > .agy-tp-ring-spin {
  position: absolute !important;
  top: 50%% !important; left: 50%% !important;
  width: max(125%%, %dpx) !important;
  aspect-ratio: 1 / 1 !important;
  background: %s !important;
  will-change: transform !important;
  animation: agy-gpu-spin %.1fs linear infinite !important;
}
`, selector, widthPx, selector, minSpinPx, grad, speed)
	} else if anim == "wave" {
		fmt.Fprintf(&sb, `
%s > .agy-tp-ring-clip {
  position: absolute !important;
  inset: 0 !important;
  padding: %.1fpx !important;
  border-radius: inherit !important;
  pointer-events: none !important;
  overflow: hidden !important;
  z-index: 4 !important;
  contain: layout paint !important;
  -webkit-mask: linear-gradient(#fff 0 0) content-box, linear-gradient(#fff 0 0) !important;
  -webkit-mask-composite: xor !important;
  mask: linear-gradient(#fff 0 0) content-box, linear-gradient(#fff 0 0) !important;
  mask-composite: exclude !important;
}
%s > .agy-tp-ring-clip > .agy-tp-ring-spin {
  position: absolute !important;
  inset: 0 !important;
  width: 200%% !important;
  height: 100%% !important;
  background: %s !important;
  will-change: transform !important;
  animation: agy-gpu-wave %.1fs linear infinite !important;
}
`, selector, widthPx, selector, waveLinear(style, c, primary), speed)
	} else if anim == "pulse" {
		fmt.Fprintf(&sb, `
%s::before {
  content: "" !important;
  position: absolute !important;
  inset: 0 !important;
  padding: %.1fpx !important;
  border-radius: inherit !important;
  background: %s !important;
  -webkit-mask: linear-gradient(#fff 0 0) content-box, linear-gradient(#fff 0 0) !important;
  -webkit-mask-composite: xor !important;
  mask: linear-gradient(#fff 0 0) content-box, linear-gradient(#fff 0 0) !important;
  mask-composite: exclude !important;
  pointer-events: none !important;
  z-index: 4 !important;
  will-change: opacity !important;
  animation: agy-gpu-pulse %.1fs ease-in-out infinite !important;
}
`, selector, widthPx, beamLinear(style, c, primary), speed)
	} else if style == "rainbow" || style == "team-beam" {
		fmt.Fprintf(&sb, `
%s::before {
  content: "" !important;
  position: absolute !important;
  inset: 0 !important;
  padding: %.1fpx !important;
  border-radius: inherit !important;
  background: %s !important;
  -webkit-mask: linear-gradient(#fff 0 0) content-box, linear-gradient(#fff 0 0) !important;
  -webkit-mask-composite: xor !important;
  mask: linear-gradient(#fff 0 0) content-box, linear-gradient(#fff 0 0) !important;
  mask-composite: exclude !important;
  pointer-events: none !important;
  z-index: 4 !important;
}
`, selector, widthPx, beamLinear(style, c, primary))
	}
	return sb.String()
}

func resolveFontStack(l ThemeLayout) string {
	switch l.FontFamily {
	case "inter":
		return `"Inter", system-ui, -apple-system, sans-serif`
	case "mono":
		return `"JetBrains Mono", "Google Sans Code", ui-monospace, SFMono-Regular, Menlo, monospace`
	case "system":
		return `system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif`
	case "serif":
		return `Georgia, "Times New Roman", Cambria, serif`
	case "custom":
		name := strings.TrimSpace(l.CustomFontName)
		if name != "" && safeFontRe.MatchString(name) {
			return fmt.Sprintf(`"%s", system-ui, -apple-system, sans-serif`, name)
		}
	}
	return ""
}

func BuildThemeCSS(st ThemeState) string {
	fabDisplay := "inline-flex"
	if !st.UI.ShowQuickFab {
		fabDisplay = "none"
	}

	if !st.Enabled {
		return fmt.Sprintf(`/* Antigravity Theme Studio: Mặc định gốc */
#agy-tp-fab {
  position: fixed; bottom: 14px; right: 20px; z-index: 99990;
  display: %s; align-items: center; gap: 6px; height: 28px; padding: 0 10px;
  border-radius: 9999px; border: 1px solid rgba(128,128,128,0.3);
  background: #1e2130; color: #f3f6ff;
  font: 500 12px/1 system-ui, -apple-system, sans-serif; cursor: pointer;
  box-shadow: 0 4px 14px rgba(0,0,0,0.22);
}
`, fabDisplay)
	}

	c := st.Colors
	b := st.Borders
	e := st.Effects
	l := st.Layout
	nav := st.Navigator
	tb := st.Titlebar
	fav := st.Favorites
	ic := st.Icons

	isDark := st.Mode != "light"
	lite := e.LiteMode

	bg := safeColor(c.Background, "#232634")
	sidebar := safeColor(c.Sidebar, "#292c3c")
	shell := safeColor(c.Shell, "#1e202c")
	composer := safeColor(c.Composer, "#2c3042")
	fg := safeColor(c.Foreground, "#e4e8f5")
	mutedFg := safeColor(c.MutedForeground, "#949bb3")
	primary := safeColor(c.Primary, "#8caaee")
	primaryFg := safeColor(c.PrimaryForeground, "#141722")
	border := safeColor(c.Border, "#3b4057")
	cardEdge := safeColor(c.CardEdge, "#444a66")
	userBubble := safeColor(c.UserBubble, "#31364b")
	userBubbleBorder := safeColor(c.UserBubbleBorder, "#4a5272")
	newConvBg := safeColor(c.NewConvBg, "#33384d")
	newConvBorder := safeColor(c.NewConvBorder, border)
	activeRowBg := safeColor(c.ActiveRowBg, "#32374d")
	codeBg := safeColor(c.CodeBg, "#1b1e2b")
	if !isDark && c.CodeBg == "" {
		codeBg = "#eff2f7"
	}

	activeRowW := clampF(b.ActiveRowWidth, 0, 4, 2)
	if activeRowW > 0 && activeRowW < 1.5 {
		activeRowW = 1.5
	}
	activeRowR := clampI(b.ActiveRowRadius, 4, 20)
	if activeRowR == 0 {
		activeRowR = 10
	}
	compW := clampF(b.ComposerWidth, 0, 4, 1.5)
	if compW > 0 && compW < 1 {
		compW = 1
	}
	compR := clampI(b.ComposerRadius, 6, 28)
	cardR := clampI(b.CardRadius, 0, 24)
	cardW := clampF(b.CardBorderWidth, 0, 3, 1)
	cardGap := clampI(b.CardGap, 0, 16)
	speed := clampF(b.AnimationSpeed, 1.2, 16, 3.5)
	glowInt := clampF(e.GlowIntensity, 0, 2, 1.0)
	glassBlur := clampI(e.GlassBlur, 0, 24)
	if lite {
		glassBlur = 0
	}
	holidayHue := clampI(e.HolidayHue, 0, 360)

	fontSize := clampI(l.FontSize, 13, 19)
	if l.FontSize == 0 {
		fontSize = 16
	}
	sidebarFontSize := clampI(l.SidebarFontSize, 11, 16)
	if l.SidebarFontSize == 0 {
		sidebarFontSize = 13
	}
	convWidth := clampI(l.ConversationWidth, 46, 96)
	if l.ConversationWidth == 0 {
		convWidth = 60
	}
	convWidthCSS := fmt.Sprintf("%drem", convWidth)
	if convWidth >= 96 {
		convWidthCSS = "100%"
	}
	bubbleR := clampI(l.BubbleRadius, 6, 26)
	if l.BubbleRadius == 0 {
		bubbleR = 18
	}
	codeR := clampI(l.CodeRadius, 4, 18)
	if l.CodeRadius == 0 {
		codeR = 10
	}

	rowPadY := "6px"
	switch l.SidebarDensity {
	case "compact":
		rowPadY = "3px"
	case "spacious":
		rowPadY = "9px"
	}

	colorScheme := "dark"
	secondary := fmt.Sprintf("color-mix(in srgb, #ffffff 8%%, %s)", bg)
	muted := fmt.Sprintf("color-mix(in srgb, #ffffff 4%%, %s)", bg)
	sidebarSec := fmt.Sprintf("color-mix(in srgb, #ffffff 9%%, %s)", sidebar)
	sidebarMuted := fmt.Sprintf("color-mix(in srgb, #ffffff 5%%, %s)", sidebar)
	codeFg := "#f2cdcd"
	highlightAlpha := "0.08"
	shadowAlpha := "0.42"
	if !isDark {
		colorScheme = "light"
		secondary = fmt.Sprintf("color-mix(in srgb, #000000 6%%, %s)", bg)
		muted = fmt.Sprintf("color-mix(in srgb, #000000 3%%, %s)", bg)
		sidebarSec = fmt.Sprintf("color-mix(in srgb, #000000 7%%, %s)", sidebar)
		sidebarMuted = fmt.Sprintf("color-mix(in srgb, #000000 4%%, %s)", sidebar)
		codeFg = "#a31515"
		highlightAlpha = "0.65"
		shadowAlpha = "0.12"
	}

	blurRule := ""
	if glassBlur > 0 {
		blurRule = fmt.Sprintf("backdrop-filter: blur(%dpx) !important;", glassBlur)
	}

	// Active Row animation mode
	activeAnim := b.ActiveRowAnim
	if activeAnim == "" {
		if b.AnimateBorders {
			activeAnim = "spin"
		} else {
			activeAnim = "static"
		}
	}
	if !b.AnimateBorders {
		activeAnim = "static"
	}

	var activeRowCSS strings.Builder
	glowSpread := int(math.Round(12 * glowInt))
	glowPct := int(math.Round(34 * glowInt))
	if glowPct > 85 {
		glowPct = 85
	}

	activeBaseShadow := "none"
	if activeAnim == "comet" {
		activeBaseShadow = fmt.Sprintf("inset 0 0 0 1px %s, 0 2px %dpx -3px color-mix(in srgb, %s %d%%, transparent)", border, glowSpread, primary, glowPct)
	} else if b.ActiveRowStyle == "neon" {
		activeBaseShadow = fmt.Sprintf("inset 0 0 0 %.1fpx %s, 0 0 %dpx -2px color-mix(in srgb, %s %d%%, transparent)", activeRowW, primary, glowSpread+4, primary, glowPct+15)
	} else if b.ActiveRowStyle == "solid" {
		activeBaseShadow = fmt.Sprintf("inset 0 0 0 %.1fpx %s", activeRowW, primary)
	} else if b.ActiveRowStyle == "rainbow" || b.ActiveRowStyle == "team-beam" {
		activeBaseShadow = fmt.Sprintf("0 2px %dpx -4px color-mix(in srgb, %s %d%%, transparent)", glowSpread, primary, glowPct)
	}

	fmt.Fprintf(&activeRowCSS, `
html[data-agy-custom-theme="on"] body[data-agy-theme] .agy-sidebar-row {
  padding-top: %s !important;
  padding-bottom: %s !important;
  font-size: %dpx !important;
  transition: transform 140ms ease, background-color 140ms ease !important;
}
html[data-agy-custom-theme="on"] body[data-agy-theme] .agy-sidebar-row[data-selected="true"] {
  position: relative !important;
  border: 0 !important;
  border-top: 0 !important;
  border-bottom: 0 !important;
  padding-top: %s !important;
  padding-bottom: %s !important;
  border-radius: %dpx !important;
  background-clip: border-box !important;
  background-color: %s !important;
  --row-bg: %s !important;
  box-shadow: %s !important;
  overflow: visible !important;
}
`, rowPadY, rowPadY, sidebarFontSize, rowPadY, rowPadY, activeRowR, activeRowBg, activeRowBg, activeBaseShadow)

	activeRowCSS.WriteString(buildRingCSS(
		`html[data-agy-custom-theme="on"] .agy-sidebar-row[data-selected="true"]`,
		b.ActiveRowStyle, activeAnim, activeRowW, speed, 480, c, primary, border, lite,
	))

	if e.RowHoverSlide && !lite {
		activeRowCSS.WriteString(`
html[data-agy-custom-theme="on"] body[data-agy-theme] .agy-sidebar-row:hover:not([data-selected="true"]) {
  transform: translateX(3px) !important;
}
`)
	}

	// New Conversation Button styling
	var newConvCSS strings.Builder
	fmt.Fprintf(&newConvCSS, `
html[data-agy-custom-theme="on"] [data-testid="new-conversation-button"].agy-sidebar-raised,
html[data-agy-custom-theme="on"] [data-testid="new-conversation-button"] {
  position: relative !important;
  background-color: %s !important; color: %s !important;
  border-radius: %dpx !important;
  box-shadow: inset 0 0 0 1px %s !important;
}
html[data-agy-custom-theme="on"] [data-testid="new-conversation-button"]:hover {
  background-color: color-mix(in srgb, %s 14%%, %s) !important;
  box-shadow: inset 0 0 0 1px %s !important;
}
`, newConvBg, fg, activeRowR, newConvBorder, primary, newConvBg, primary)

	if b.NewConvStyle == "rainbow" || b.NewConvStyle == "team-beam" {
		newConvCSS.WriteString(buildRingCSS(
			`html[data-agy-custom-theme="on"] [data-testid="new-conversation-button"]`,
			b.NewConvStyle, "static", 1.5, speed, 480, c, primary, border, true,
		))
	} else if b.NewConvStyle == "neon" {
		fmt.Fprintf(&newConvCSS, `
html[data-agy-custom-theme="on"] [data-testid="new-conversation-button"] {
  box-shadow: inset 0 0 0 1.5px %s, 0 0 14px -4px color-mix(in srgb, %s 55%%, transparent) !important;
}
`, primary, primary)
	}

	// Composer Border CSS (clean single border + optional GPU spin/comet/wave/pulse!)
	compAnim := b.ComposerAnim
	if compAnim == "" {
		compAnim = "static"
	}
	if !b.AnimateBorders {
		compAnim = "static"
	}

	var composerCSS strings.Builder
	compGlowPx := int(math.Round(22 * glowInt))
	compGlowPct := int(math.Round(40 * glowInt))
	if compGlowPct > 85 {
		compGlowPct = 85
	}

	fmt.Fprintf(&composerCSS, `
html[data-agy-custom-theme="on"] body[data-agy-theme] #antigravity\.agentSidePanelInputBox.surface-composer,
html[data-agy-custom-theme="on"] body[data-agy-theme] .surface-composer {
  position: relative !important;
  padding: 0 !important;
  border: 0 !important;
  border-radius: %dpx !important;
  background: %s !important;
  box-shadow: inset 0 0 0 1px %s, 0 10px 28px -10px rgba(0,0,0,%s) !important;
}
html[data-agy-custom-theme="on"] body[data-agy-theme] .surface-composer > .surface-composer-card,
html[data-agy-custom-theme="on"] body[data-agy-theme] .surface-composer:focus-within > .surface-composer-card {
  border: 0 !important;
  border-radius: inherit !important;
  background-color: %s !important;
  box-shadow: none !important;
  %s
}
`, compR, composer, border, shadowAlpha, composer, blurRule)

	if b.ComposerStyle == "glow" {
		fmt.Fprintf(&composerCSS, `
html[data-agy-custom-theme="on"] body[data-agy-theme] #antigravity\.agentSidePanelInputBox.surface-composer,
html[data-agy-custom-theme="on"] body[data-agy-theme] .surface-composer {
  box-shadow:
    inset 0 0 0 %.1fpx color-mix(in srgb, %s 52%%, %s),
    0 0 %dpx -6px color-mix(in srgb, %s %d%%, transparent),
    0 10px 28px -10px rgba(0,0,0,%s) !important;
}
html[data-agy-custom-theme="on"] body[data-agy-theme] .surface-composer:focus-within {
  box-shadow:
    inset 0 0 0 %.1fpx %s,
    0 0 %dpx -4px color-mix(in srgb, %s %d%%, transparent),
    0 10px 28px -10px rgba(0,0,0,%s) !important;
}
`, compW, primary, cardEdge, compGlowPx, primary, compGlowPct, shadowAlpha, math.Max(compW, 1.5), primary, compGlowPx+6, primary, compGlowPct+14, shadowAlpha)
	} else if b.ComposerStyle == "glass" {
		fmt.Fprintf(&composerCSS, `
html[data-agy-custom-theme="on"] body[data-agy-theme] #antigravity\.agentSidePanelInputBox.surface-composer,
html[data-agy-custom-theme="on"] body[data-agy-theme] .surface-composer {
  background: color-mix(in srgb, %s 84%%, transparent) !important;
  box-shadow:
    inset 0 0 0 %.1fpx rgba(255,255,255,%s),
    0 12px 30px -12px rgba(0,0,0,%s) !important;
}
html[data-agy-custom-theme="on"] body[data-agy-theme] .surface-composer > .surface-composer-card {
  background-color: transparent !important;
}
`, composer, compW, highlightAlpha, shadowAlpha)
	} else if b.ComposerStyle == "solid" {
		fmt.Fprintf(&composerCSS, `
html[data-agy-custom-theme="on"] body[data-agy-theme] #antigravity\.agentSidePanelInputBox.surface-composer,
html[data-agy-custom-theme="on"] body[data-agy-theme] .surface-composer {
  box-shadow: inset 0 0 0 %.1fpx %s, 0 8px 22px -10px rgba(0,0,0,%s) !important;
}
`, compW, cardEdge, shadowAlpha)
	} else if b.ComposerStyle == "rainbow" || b.ComposerStyle == "team-beam" {
		fmt.Fprintf(&composerCSS, `
html[data-agy-custom-theme="on"] body[data-agy-theme] #antigravity\.agentSidePanelInputBox.surface-composer,
html[data-agy-custom-theme="on"] body[data-agy-theme] .surface-composer {
  box-shadow: 0 0 %dpx -8px color-mix(in srgb, %s %d%%, transparent), 0 10px 28px -10px rgba(0,0,0,%s) !important;
}
`, compGlowPx, primary, compGlowPct, shadowAlpha)
	}

	composerCSS.WriteString(buildRingCSS(
		`html[data-agy-custom-theme="on"] body[data-agy-theme] .surface-composer`,
		b.ComposerStyle, compAnim, compW, speed, 1100, c, primary, border, lite,
	))

	// User Bubble style
	var bubbleCSS string
	switch l.BubbleStyle {
	case "tinted":
		bubbleCSS = fmt.Sprintf(`
html[data-agy-custom-theme="on"] .agy-user-bubble {
  border-radius: %dpx !important;
  background-color: color-mix(in srgb, %s 22%%, %s) !important; color: %s !important;
  box-shadow: inset 0 0 0 1px color-mix(in srgb, %s 60%%, %s) !important;
}
`, bubbleR, primary, userBubble, fg, primary, userBubbleBorder)
	case "outline":
		bubbleCSS = fmt.Sprintf(`
html[data-agy-custom-theme="on"] .agy-user-bubble {
  border-radius: %dpx !important;
  background-color: transparent !important; color: %s !important;
  box-shadow: inset 0 0 0 1.5px %s !important;
}
`, bubbleR, fg, primary)
	default:
		bubbleCSS = fmt.Sprintf(`
html[data-agy-custom-theme="on"] .agy-user-bubble {
  border-radius: %dpx !important;
  background-color: %s !important; color: %s !important;
  box-shadow: inset 0 0 0 1px %s !important;
}
`, bubbleR, userBubble, fg, userBubbleBorder)
	}

	// Font override
	fontCSS := ""
	if stack := resolveFontStack(l); stack != "" {
		fontCSS = fmt.Sprintf(`
html[data-agy-custom-theme="on"] body,
html[data-agy-custom-theme="on"] body[data-agy-font],
html[data-agy-custom-theme="on"] body[data-agy-font] :where(.font-sans) {
  --font-sans: %s !important;
  font-family: %s !important;
}
`, stack, stack)
	}

	// Ambient top radial glow in chat canvas
	topGlowCSS := ""
	if e.AmbientTopGlow {
		topGlowCSS = fmt.Sprintf(`
html[data-agy-custom-theme="on"] .agy-sheet[data-sheet-inset] [data-main-content-body] {
  background-image: radial-gradient(65%% 36%% at 50%% 0%%, color-mix(in srgb, %s 16%%, transparent) 0%%, transparent 100%%) !important;
}
`, primary)
	}

	// Built-in holiday snow control
	holidayCSS := ""
	switch e.HolidaySnow {
	case "hide":
		holidayCSS = `
html[data-agy-custom-theme="on"] [data-testid="holiday-snow-overlay"],
html[data-agy-custom-theme="on"] [data-testid="holiday-frost-overlay"],
html[data-agy-custom-theme="on"] [data-testid="holiday-frost-dismiss-button"] {
  display: none !important;
}
`
	case "tint":
		holidayCSS = fmt.Sprintf(`
html[data-agy-custom-theme="on"] [data-testid="holiday-snow-overlay"],
html[data-agy-custom-theme="on"] [data-testid="holiday-frost-overlay"] {
  filter: hue-rotate(%ddeg) saturate(1.3) !important;
}
`, holidayHue)
	}

	// Watermark or Full Chat Wallpaper
	watermarkCSS := ""
	if ic.WatermarkEnabled {
		if wmURL := ResolveIconURL(ic.WatermarkIconID, ic.WatermarkCustomData, ic.UploadedIcons); wmURL != "" {
			wmOp := clampF(ic.WatermarkOpacity, 0.01, 0.45, 0.07)
			if ic.WatermarkMode == "wallpaper" {
				watermarkCSS = fmt.Sprintf(`
html[data-agy-custom-theme="on"] [data-main-content-body]::before {
  content: "" !important;
  position: absolute !important;
  inset: 0 !important;
  background-image: url("%s") !important;
  background-repeat: no-repeat !important;
  background-position: center center !important;
  background-size: cover !important;
  opacity: %.2f !important;
  pointer-events: none !important;
  z-index: 0 !important;
}
`, wmURL, wmOp)
			} else {
				wmSize := clampI(ic.WatermarkSize, 80, 460)
				watermarkCSS = fmt.Sprintf(`
html[data-agy-custom-theme="on"] [data-main-content-body]::before {
  content: "" !important;
  position: absolute !important;
  inset: 0 !important;
  background-image: url("%s") !important;
  background-repeat: no-repeat !important;
  background-position: center 45%% !important;
  background-size: %dpx auto !important;
  opacity: %.2f !important;
  pointer-events: none !important;
  z-index: 0 !important;
}
`, wmURL, wmSize, wmOp)
			}
		}
	}

	sidebarDividerRule := ""
	if b.SidebarDivider {
		sidebarDividerRule = fmt.Sprintf("border-right: 1px solid %s !important;", border)
	}

	cssStarsRule := ""
	if e.AmbientParticles == "css-stars" && !lite {
		cssStarsRule = fmt.Sprintf(`
#agy-tp-composer-ridge::before {
  content: "";
  position: absolute;
  left: -8px; right: -8px; bottom: 4px; height: 68px;
  pointer-events: none;
  background-image:
    radial-gradient(1.5px 1.5px at 7%% 70%%, %s, transparent),
    radial-gradient(1.5px 1.5px at 14%% 28%%, #fff, transparent),
    radial-gradient(2px 2px at 22%% 58%%, %s, transparent),
    radial-gradient(1.2px 1.2px at 31%% 22%%, #fff, transparent),
    radial-gradient(1.5px 1.5px at 42%% 45%%, %s, transparent),
    radial-gradient(1.2px 1.2px at 56%% 25%%, #fff, transparent),
    radial-gradient(1.8px 1.8px at 67%% 60%%, %s, transparent),
    radial-gradient(1.2px 1.2px at 78%% 20%%, #fff, transparent),
    radial-gradient(1.6px 1.6px at 86%% 52%%, %s, transparent),
    radial-gradient(1.4px 1.4px at 94%% 32%%, #fff, transparent);
  opacity: 0.65;
}
`, primary, primary, primary, primary, primary)
	}

	animPropCSS := ""
	if !lite {
		animPropCSS = `
#agy-tp-composer-ridge .agy-tp-bob { animation: agy-tp-bob 2.2s ease-in-out infinite; will-change: transform; }
#agy-tp-composer-ridge .agy-tp-bob-slow { animation: agy-tp-bob 3.4s ease-in-out infinite 0.5s; will-change: transform; }
#agy-tp-composer-ridge .agy-tp-float { animation: agy-tp-float 3.8s ease-in-out infinite; will-change: transform; }
#agy-tp-composer-ridge .agy-tp-spin { animation: agy-tp-icon-spin 5s linear infinite; will-change: transform; }
#agy-tp-composer-ridge .agy-tp-patrol { position: absolute; left: 4px; bottom: 2px; z-index: 4; animation: agy-tp-patrol 14s linear infinite; will-change: transform; }
#agy-tp-composer-ridge .agy-tp-roll { position: absolute; left: 4px; bottom: 2px; z-index: 4; animation: agy-tp-roll 10s ease-in-out infinite; will-change: transform; }
`
	}

	// Customizable Ridge Line (Dải sáng / đường line dưới chân icon thanh chat)
	ridgeH := clampI(e.RidgeLineHeight, 1, 8)
	if e.RidgeLineHeight == 0 {
		ridgeH = 3
	}
	ridgeCol := safeColor(e.RidgeLineColor, primary)
	ridgeBg := fmt.Sprintf(
		"linear-gradient(90deg, transparent 0%%, color-mix(in srgb, %s 55%%, #e2f1ff) 12%%, #f8fcff 50%%, color-mix(in srgb, %s 55%%, #dbeafe) 88%%, transparent 100%%)",
		primary, primary,
	)
	ridgeShadow := "none"
	switch e.RidgeLineStyle {
	case "rainbow":
		ridgeBg = "linear-gradient(90deg, transparent 0%, #ff5e7e 10%, #ff9a5a 26%, #fde047 42%, #2ee59d 58%, #38bdf8 74%, #a78bfa 90%, transparent 100%)"
		ridgeShadow = fmt.Sprintf("0 0 %dpx color-mix(in srgb, %s 45%%, transparent)", int(math.Round(10*glowInt)), primary)
	case "team":
		a := safeColor(c.BeamColorA, "#ff5f6d")
		bCol := safeColor(c.BeamColorB, "#ffc371")
		cc := safeColor(c.BeamColorC, "#38ef7d")
		ridgeBg = fmt.Sprintf("linear-gradient(90deg, transparent 0%%, %s 14%%, %s 50%%, %s 86%%, transparent 100%%)", a, bCol, cc)
		ridgeShadow = fmt.Sprintf("0 0 %dpx color-mix(in srgb, %s 45%%, transparent)", int(math.Round(10*glowInt)), a)
	case "neon":
		ridgeBg = fmt.Sprintf("linear-gradient(90deg, transparent 0%%, %s 12%%, #ffffff 50%%, %s 88%%, transparent 100%%)", primary, primary)
		ridgeShadow = fmt.Sprintf("0 0 %dpx %s, 0 0 %dpx color-mix(in srgb, %s 55%%, transparent)", int(math.Round(8*glowInt)), primary, int(math.Round(18*glowInt)), primary)
	case "grass":
		ridgeBg = "linear-gradient(90deg, transparent 0%, #15803d 8%, #22c55e 30%, #4ade80 50%, #22c55e 70%, #15803d 92%, transparent 100%)"
		ridgeShadow = "0 0 8px rgba(34, 197, 94, 0.35)"
	case "custom":
		ridgeBg = fmt.Sprintf("linear-gradient(90deg, transparent 0%%, %s 10%%, %s 90%%, transparent 100%%)", ridgeCol, ridgeCol)
		ridgeShadow = fmt.Sprintf("0 0 %dpx color-mix(in srgb, %s 55%%, transparent)", int(math.Round(10*glowInt)), ridgeCol)
	}

	ridgeAnimRule := ""
	if !lite {
		if e.RidgeLineAnim == "pulse" {
			ridgeAnimRule = fmt.Sprintf("animation: agy-gpu-pulse %.1fs ease-in-out infinite; will-change: opacity;", speed)
		} else if e.RidgeLineAnim == "wave" {
			ridgeAnimRule = fmt.Sprintf("background-size: 200%% 100%%; animation: agy-line-shimmer %.1fs linear infinite;", speed)
		}
	}

	ridgeLineCSS := fmt.Sprintf(`#agy-tp-composer-ridge .agy-tp-snow-bank {
  position: absolute; left: 0; right: 0; bottom: 0; height: %dpx;
  border-radius: 999px;
  background: %s;
  box-shadow: %s;
  opacity: 0.88;
  %s
}`, ridgeH, ridgeBg, ridgeShadow, ridgeAnimRule)

	// --- Conversation Turn Navigator Dots (Image 1) ---
	navSize := clampI(nav.Size, 4, 12)
	if nav.Size == 0 {
		navSize = 6
	}
	navDotCol := safeColor(nav.DotColor, mutedFg)
	navActCol := safeColor(nav.ActiveColor, primary)
	navW, navH, navRad, navRot := navSize, navSize, "9999px", "none"
	switch nav.Shape {
	case "dash":
		navW, navH, navRad = navSize*2+2, max(3, navSize/2), "9999px"
	case "square":
		navW, navH, navRad = navSize, navSize, "2px"
	case "diamond":
		navW, navH, navRad, navRot = navSize, navSize, "1.5px", "rotate(45deg)"
	case "pill-v":
		navW, navH, navRad = max(3, navSize/2), navSize+4, "9999px"
	}
	navVisCSS := ""
	switch nav.Visibility {
	case "hidden":
		navVisCSS = `html[data-agy-custom-theme="on"] [data-testid="conversation-navigator"] { display: none !important; }`
	case "hover":
		navVisCSS = `
html[data-agy-custom-theme="on"] [data-testid="conversation-navigator"] { opacity: 0.12 !important; transition: opacity 180ms ease !important; pointer-events: auto !important; }
html[data-agy-custom-theme="on"] [data-testid="conversation-navigator"]:hover { opacity: 1 !important; }
`
	}
	navDotBg := navDotCol
	navActBg := navActCol
	if nav.Rainbow {
		navDotBg = "linear-gradient(135deg, #ff5e7e, #fde047, #2ee59d, #38bdf8, #a78bfa)"
		navActBg = "linear-gradient(135deg, #ff5e7e, #fde047, #38bdf8)"
	}
	navGlowCSS := "none"
	if nav.Glow {
		navGlowCSS = fmt.Sprintf("0 0 %dpx %s", int(math.Round(8*glowInt)), navActCol)
	}
	navigatorCSS := fmt.Sprintf(`
%s
html[data-agy-custom-theme="on"] [data-testid="conversation-navigator-turn"] > span {
  width: %dpx !important;
  height: %dpx !important;
  border-radius: %s !important;
  background: %s !important;
  transform: %s !important;
  opacity: 0.58 !important;
  transition: transform 150ms ease, opacity 150ms ease, box-shadow 150ms ease !important;
}
html[data-agy-custom-theme="on"] [data-testid="conversation-navigator-turn"]:hover > span,
html[data-agy-custom-theme="on"] [data-testid="conversation-navigator-turn"][aria-current="true"] > span,
html[data-agy-custom-theme="on"] [data-testid="conversation-navigator-turn"] > span.bg-foreground {
  background: %s !important;
  opacity: 1 !important;
  box-shadow: %s !important;
  transform: %s scale(1.35) !important;
}
`, navVisCSS, navW, navH, navRad, navDotBg, navRot, navActBg, navGlowCSS, strings.ReplaceAll(navRot, "none", ""))

	// --- Top Titlebar / Breadcrumbs (Image 2) ---
	tbSize := clampI(tb.FontSize, 12, 18)
	if tb.FontSize == 0 {
		tbSize = 14
	}
	tbWeight := tb.FontWeight
	if tbWeight < 300 || tbWeight > 800 {
		tbWeight = 500
	}
	tbProjCol := safeColor(tb.ProjectColor, mutedFg)
	tbTitleCol := safeColor(tb.TitleColor, fg)
	var titlebarCSS strings.Builder
	fmt.Fprintf(&titlebarCSS, `
html[data-agy-custom-theme="on"] [data-testid="breadcrumb-segment"] {
  font-size: %dpx !important;
  font-weight: %d !important;
  color: %s !important;
}
html[data-agy-custom-theme="on"] a[data-testid="breadcrumb-segment"] {
  color: %s !important;
}
`, tbSize, tbWeight, tbTitleCol, tbProjCol)

	switch tb.Style {
	case "pill":
		fmt.Fprintf(&titlebarCSS, `
html[data-agy-custom-theme="on"] [data-testid="breadcrumb-segment"] {
  background: color-mix(in srgb, %s 82%%, %s) !important;
  border: 1px solid %s !important;
  border-radius: 9999px !important;
  padding: 0 10px !important;
  height: 24px !important;
}
html[data-agy-custom-theme="on"] span[data-testid="breadcrumb-segment"] {
  border-color: color-mix(in srgb, %s 50%%, %s) !important;
}
`, composer, primary, border, primary, border)
	case "gradient":
		fmt.Fprintf(&titlebarCSS, `
html[data-agy-custom-theme="on"] span[data-testid="breadcrumb-segment"] {
  background: %s !important;
  -webkit-background-clip: text !important;
  background-clip: text !important;
  color: transparent !important;
  font-weight: 700 !important;
}
`, beamLinear("rainbow", c, primary))
	case "underline":
		fmt.Fprintf(&titlebarCSS, `
html[data-agy-custom-theme="on"] span[data-testid="breadcrumb-segment"] {
  position: relative !important;
  border-bottom: 2px solid %s !important;
  border-radius: 4px 4px 0 0 !important;
}
`, primary)
	}

	// --- Favorite Conversations & Anti-Mistype Chat Guard ---
	favDefCol := safeColor(fav.DefaultColor, "#f59e0b")
	var favCSS strings.Builder
	fmt.Fprintf(&favCSS, `
.agy-tp-fav-btn {
  display: %s; align-items: center; justify-content: center;
  width: 20px; height: 20px; border: none; background: transparent;
  color: %s; font-size: 13px; line-height: 1; cursor: pointer;
  border-radius: 5px; padding: 0; margin-right: 4px; flex-shrink: 0;
  opacity: 0; transition: opacity 140ms ease, transform 140ms ease, color 140ms ease;
}
.agy-sidebar-row:hover .agy-tp-fav-btn,
.agy-sidebar-row[data-agy-fav="true"] .agy-tp-fav-btn { opacity: 1; }
.agy-tp-fav-btn:hover { transform: scale(1.2); color: %s; }
.agy-sidebar-row[data-agy-fav="true"] .agy-tp-fav-btn { color: var(--agy-fav-color, %s); text-shadow: 0 0 8px color-mix(in srgb, var(--agy-fav-color, %s) 65%%, transparent); }
.agy-tp-fav-tag {
  display: inline-flex; align-items: center; gap: 3px;
  font-size: 10px; font-weight: 700; letter-spacing: 0.03em;
  padding: 1px 6px; border-radius: 9999px; margin-left: 5px; flex-shrink: 0;
  background: color-mix(in srgb, var(--agy-fav-color, %s) 22%%, transparent);
  border: 1px solid color-mix(in srgb, var(--agy-fav-color, %s) 65%%, transparent);
  color: var(--agy-fav-color, %s);
}
`,
		func() string {
			if fav.Enabled && fav.ShowStarOnRow {
				return "inline-flex"
			}
			return "none"
		}(),
		mutedFg, favDefCol, favDefCol, favDefCol, favDefCol, favDefCol, favDefCol,
	)

	if fav.Enabled {
		switch fav.RowStyle {
		case "border":
			favCSS.WriteString(`
html[data-agy-custom-theme="on"] .agy-sidebar-row[data-agy-fav="true"]:not([data-selected="true"]) {
  box-shadow: inset 0 0 0 1.5px color-mix(in srgb, var(--agy-fav-color, #f59e0b) 75%, transparent) !important;
  background-color: color-mix(in srgb, var(--agy-fav-color, #f59e0b) 8%, transparent) !important;
}
`)
		case "glow":
			favCSS.WriteString(`
html[data-agy-custom-theme="on"] .agy-sidebar-row[data-agy-fav="true"]:not([data-selected="true"]) {
  box-shadow: inset 0 0 0 1.5px var(--agy-fav-color, #f59e0b), 0 0 12px -4px color-mix(in srgb, var(--agy-fav-color, #f59e0b) 65%, transparent) !important;
  background-color: color-mix(in srgb, var(--agy-fav-color, #f59e0b) 10%, transparent) !important;
}
`)
		case "tint":
			favCSS.WriteString(`
html[data-agy-custom-theme="on"] .agy-sidebar-row[data-agy-fav="true"]:not([data-selected="true"]) {
  background-color: color-mix(in srgb, var(--agy-fav-color, #f59e0b) 16%, transparent) !important;
}
`)
		default: // left-bar
			favCSS.WriteString(`
html[data-agy-custom-theme="on"] .agy-sidebar-row[data-agy-fav="true"]:not([data-selected="true"]) {
  box-shadow: inset 3px 0 0 0 var(--agy-fav-color, #f59e0b) !important;
  background-color: color-mix(in srgb, var(--agy-fav-color, #f59e0b) 7%, transparent) !important;
}
`)
		}

		// Anti-Mistype Active Guard when inside a Favorited Conversation!
		if fav.GuardComposer {
			favCSS.WriteString(`
html[data-agy-custom-theme="on"][data-agy-fav-active="true"] body[data-agy-theme] #antigravity\.agentSidePanelInputBox.surface-composer,
html[data-agy-custom-theme="on"][data-agy-fav-active="true"] body[data-agy-theme] .surface-composer {
  box-shadow:
    inset 0 0 0 2px var(--agy-active-fav-color, #f59e0b),
    0 0 22px -6px color-mix(in srgb, var(--agy-active-fav-color, #f59e0b) 55%, transparent) !important;
}
`)
		}
		if fav.GuardFrame {
			favCSS.WriteString(`
html[data-agy-custom-theme="on"][data-agy-fav-active="true"] .agy-sheet[data-sheet-inset] [data-main-content-body]::after {
  box-shadow: inset 0 0 0 1.5px color-mix(in srgb, var(--agy-active-fav-color, #f59e0b) 65%, transparent) !important;
}
`)
		}
	}

	favCSS.WriteString(`
#agy-tp-title-fav-badge {
  display: inline-flex; align-items: center; gap: 4px; height: 22px; padding: 0 9px;
  border-radius: 9999px; margin-left: 8px; font-size: 11px; font-weight: 700;
  background: color-mix(in srgb, var(--agy-active-fav-color, #f59e0b) 20%, transparent);
  border: 1px solid color-mix(in srgb, var(--agy-active-fav-color, #f59e0b) 75%, transparent);
  color: var(--agy-active-fav-color, #f59e0b);
  box-shadow: 0 0 10px -2px color-mix(in srgb, var(--agy-active-fav-color, #f59e0b) 45%, transparent);
  white-space: nowrap; flex-shrink: 0;
}
#agy-tp-composer-fav-pill {
  display: inline-flex; align-items: center; gap: 4px; height: 22px; padding: 0 8px;
  border-radius: 9999px; margin-left: 6px; font-size: 11px; font-weight: 700;
  background: color-mix(in srgb, var(--agy-active-fav-color, #f59e0b) 18%, transparent);
  border: 1px solid color-mix(in srgb, var(--agy-active-fav-color, #f59e0b) 70%, transparent);
  color: var(--agy-active-fav-color, #f59e0b);
  white-space: nowrap; flex-shrink: 0; pointer-events: none;
}
#agy-tp-title-clock {
  display: inline-flex; align-items: center; height: 22px; padding: 0 8px; margin-right: 6px;
  border-radius: 9999px; font: 600 11px/1 ui-monospace, monospace;
  background: color-mix(in srgb, var(--card) 85%, transparent);
  border: 1px solid var(--border); color: var(--muted-foreground);
}
`)

	// --- Bonus Creative Effects ---
	var bonusCSS strings.Builder
	if e.SidebarAutoDim {
		bonusCSS.WriteString(`
html[data-agy-custom-theme="on"] [data-testid="sidebar-split"] > div:first-child {
  opacity: 0.62 !important;
  transition: opacity 220ms ease !important;
}
html[data-agy-custom-theme="on"] [data-testid="sidebar-split"] > div:first-child:hover,
html[data-agy-custom-theme="on"] [data-testid="sidebar-split"] > div:first-child:focus-within {
  opacity: 1 !important;
}
`)
	}
	if e.SendBtnGlow {
		fmt.Fprintf(&bonusCSS, `
html[data-agy-custom-theme="on"] .agy-composer-footer button[type="submit"],
html[data-agy-custom-theme="on"] .agy-composer-footer .agy-stop-button {
  box-shadow: 0 0 %dpx -2px color-mix(in srgb, %s 65%%, transparent) !important;
}
`, int(math.Round(14*glowInt)), primary)
	}

	var out strings.Builder
	fmt.Fprintf(&out, `/* Antigravity Theme Studio v2.3 (Go Zero-Dep, GPU-Optimized) */
@keyframes agy-gpu-spin {
  from { transform: translate3d(-50%%, -50%%, 0) rotate(0deg); }
  to { transform: translate3d(-50%%, -50%%, 0) rotate(360deg); }
}
@keyframes agy-gpu-wave {
  from { transform: translate3d(0%%, 0, 0); }
  to { transform: translate3d(-50%%, 0, 0); }
}
@keyframes agy-gpu-pulse {
  0%%, 100%% { opacity: 0.42; }
  50%% { opacity: 1; }
}
@keyframes agy-tp-bob {
  0%%, 100%% { transform: translate3d(0, 0, 0); }
  50%% { transform: translate3d(0, -4px, 0); }
}
@keyframes agy-tp-float {
  0%%, 100%% { transform: translate3d(0, 0, 0) rotate(-3deg); }
  50%% { transform: translate3d(0, -5px, 0) rotate(3deg); }
}
@keyframes agy-tp-icon-spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}
@keyframes agy-tp-patrol {
  0%%   { transform: translate3d(0, 0, 0) scaleX(1); }
  12%%  { transform: translate3d(calc((100cqi - 36px) * 0.25), -3px, 0) scaleX(1); }
  25%%  { transform: translate3d(calc((100cqi - 36px) * 0.50), 0, 0) scaleX(1); }
  37%%  { transform: translate3d(calc((100cqi - 36px) * 0.75), -3px, 0) scaleX(1); }
  49%%  { transform: translate3d(calc(100cqi - 36px), 0, 0) scaleX(1); }
  50%%  { transform: translate3d(calc(100cqi - 36px), 0, 0) scaleX(-1); }
  62%%  { transform: translate3d(calc((100cqi - 36px) * 0.75), -3px, 0) scaleX(-1); }
  75%%  { transform: translate3d(calc((100cqi - 36px) * 0.50), 0, 0) scaleX(-1); }
  87%%  { transform: translate3d(calc((100cqi - 36px) * 0.25), -3px, 0) scaleX(-1); }
  99%%  { transform: translate3d(0, 0, 0) scaleX(-1); }
  100%% { transform: translate3d(0, 0, 0) scaleX(1); }
}
@keyframes agy-tp-roll {
  0%%   { transform: translate3d(0, 0, 0) rotate(0deg); }
  50%%  { transform: translate3d(calc(100cqi - 36px), 0, 0) rotate(720deg); }
  100%% { transform: translate3d(0, 0, 0) rotate(0deg); }
}
@keyframes agy-line-shimmer {
  from { background-position: 0%% 50%%; }
  to { background-position: 200%% 50%%; }
}

html[data-agy-custom-theme="on"] {
  color-scheme: %s !important;
  font-size: %dpx !important;
  --max-conversation-width: %s !important;
  --background: %s !important;
  --content: %s !important;
  --foreground: %s !important;
  --primary: %s !important;
  --primary-foreground: %s !important;
  --cta: %s !important;
  --cta-foreground: %s !important;
  --link: %s !important;
  --secondary: %s !important;
  --secondary-foreground: color-mix(in srgb, %s 80%%, %s) !important;
  --muted: %s !important;
  --muted-foreground: %s !important;
  --placeholder: color-mix(in srgb, %s 38%%, %s) !important;
  --sidebar: %s !important;
  --sidebar-secondary: %s !important;
  --sidebar-muted: %s !important;
  --shell: %s !important;
  --shell-canvas: %s !important;
  --card: %s !important;
  --card-border: %s !important;
  --border: %s !important;
  --glass: %s !important;
  --glass-border: %s !important;
  --glass-highlight: rgba(255,255,255,%s) !important;
  --onyx-frame: %s !important;
  --onyx-well: %s !important;
  --onyx-raised: %s !important;
  --onyx-selected: %s !important;
  --onyx-key: %s !important;
  --nux-composer-radius: %dpx !important;
  --nux-composer-frame-radius: %dpx !important;
  --nux-focus-ring: %s !important;
  --card-edge: %s !important;
  --card-radius: %dpx !important;
  --card-gap: %dpx !important;
  --sash-line: %s !important;
  --sash-glow: color-mix(in srgb, %s 35%%, transparent) !important;
  --code-foreground: %s !important;
  --editor-code-block-background: %s !important;
}

%s

html[data-agy-custom-theme="on"] body { background-color: %s !important; color: %s !important; }
html[data-agy-custom-theme="on"] .agy-shell,
html[data-agy-custom-theme="on"] .agy-inset-shell {
  --shell-canvas: %s !important; --card-edge: %s !important; --card-radius: %dpx !important; --card-gap: %dpx !important;
  background-color: %s !important;
}
html[data-agy-custom-theme="on"] .agy-sheet[data-sheet-inset] [data-main-content-body],
html[data-agy-custom-theme="on"] .agy-inset-shell [data-side-panel-body] {
  background-color: %s !important; border-radius: %dpx !important;
}
%s
html[data-agy-custom-theme="on"] .agy-sheet[data-sheet-inset] [data-main-content-body]::after,
html[data-agy-custom-theme="on"] .agy-inset-shell [data-side-panel-body]::after {
  box-shadow: inset 0 0 0 %.1fpx %s !important;
}

html[data-agy-custom-theme="on"] [data-testid="sidebar-split"] .bg-sidebar { background-color: %s !important; }
html[data-agy-custom-theme="on"] [data-testid="sidebar-split"] > div:first-child > .bg-sidebar { %s }
html[data-agy-custom-theme="on"] .agy-sidebar-row:hover:not([data-selected="true"]) { background-color: %s !important; }
html[data-agy-custom-theme="on"] [data-testid="plugins-section-header"],
html[data-agy-custom-theme="on"] [data-testid="section-header"] { background-color: %s !important; color: %s !important; }

%s
%s
%s
%s

html[data-agy-custom-theme="on"] pre,
html[data-agy-custom-theme="on"] .code-block {
  background-color: %s !important;
  border-radius: %dpx !important;
  border-color: %s !important;
}

html[data-agy-custom-theme="on"] .agy-scroll-bottom { background-color: %s !important; color: %s !important; border-color: %s !important; }
html[data-agy-custom-theme="on"] [data-testid="overlay-scrollbar-thumb"] { background-color: color-mix(in srgb, %s 45%%, %s) !important; }

%s
%s
%s
%s
%s
%s

#agy-tp-composer-ridge {
  position: absolute; left: 20px; right: 20px; bottom: 100%%; height: 42px;
  pointer-events: none; z-index: 6; display: flex; align-items: flex-end;
  justify-content: space-between; padding: 0 6px 1px; overflow: visible;
  container-type: inline-size; contain: layout style;
}
%s
%s
#agy-tp-composer-ridge .agy-tp-scene-group { position: relative; z-index: 2; display: inline-flex; align-items: flex-end; gap: 10px; min-width: 1px; }
#agy-tp-composer-ridge .agy-tp-item-img { display: block; object-fit: contain; border-radius: 5px; }
%s

#agy-tp-particles-canvas {
  position: absolute; left: -10px; right: -10px; bottom: calc(100%% - 4px);
  width: calc(100%% + 20px); height: 84px; pointer-events: none; z-index: 5;
}
.agy-tp-brand-img { width: 20px; height: 20px; object-fit: contain; border-radius: 5px; flex-shrink: 0; }
.agy-tp-brand-badge { width: 17px; height: 17px; object-fit: contain; border-radius: 4px; margin-left: 5px; flex-shrink: 0; }
.agy-tp-row-crest { width: 15px; height: 15px; object-fit: contain; border-radius: 3px; margin-right: 6px; flex-shrink: 0; align-self: center; }

#agy-tp-fab {
  position: fixed; bottom: 14px; right: 20px; z-index: 99990;
  display: %s; align-items: center; gap: 6px; height: 28px; padding: 0 10px;
  border-radius: 9999px; border: 1px solid color-mix(in srgb, %s 45%%, %s);
  background: %s; color: %s;
  font: 500 12px/1 system-ui, -apple-system, sans-serif; cursor: pointer;
  box-shadow: 0 4px 16px rgba(0,0,0,0.3);
}
#agy-tp-fab:hover { border-color: %s; }

#agy-tp-popover {
  position: fixed; bottom: 50px; right: 20px; width: 300px; max-height: 70vh; overflow-y: auto;
  z-index: 99991; border-radius: 12px; border: 1px solid %s; background: %s; color: %s;
  box-shadow: 0 14px 36px rgba(0,0,0,0.42); padding: 11px;
  font: 400 12px/1.4 system-ui, -apple-system, sans-serif; contain: content;
}
#agy-tp-popover h4 { margin: 0 0 8px; font-size: 13px; font-weight: 600; display: flex; align-items: center; justify-content: space-between; }
#agy-tp-popover .agy-tp-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 5px; margin-bottom: 9px; }
#agy-tp-popover .agy-tp-btn { border: 1px solid %s; background: %s; color: %s; border-radius: 8px; padding: 5px 8px; font-size: 11.5px; text-align: left; cursor: pointer; }
#agy-tp-popover .agy-tp-btn:hover, #agy-tp-popover .agy-tp-btn.active { border-color: %s; }
#agy-tp-popover .agy-tp-btn.active { background: color-mix(in srgb, %s 20%%, %s); font-weight: 600; }
#agy-tp-popover .agy-tp-row { display: flex; align-items: center; justify-content: space-between; gap: 8px; margin: 5px 0; }
#agy-tp-popover select, #agy-tp-popover input[type="color"] { background: %s; color: %s; border: 1px solid %s; border-radius: 6px; padding: 2px 5px; font-size: 11.5px; }
#agy-tp-popover .agy-tp-footer { display: flex; gap: 6px; margin-top: 9px; padding-top: 8px; border-top: 1px solid %s; }

%s
`,
		colorScheme, fontSize, convWidthCSS, bg, bg, fg, primary, primaryFg, primary, primaryFg, primary,
		secondary, fg, bg, muted, mutedFg, fg, bg, sidebar, sidebarSec, sidebarMuted,
		shell, shell, composer, border, border, composer, border, highlightAlpha,
		bg, muted, composer, activeRowBg, secondary, compR, compR, primary, cardEdge, cardR, cardGap, primary, primary, codeFg, codeBg,
		fontCSS,
		shell, fg,
		shell, cardEdge, cardR, cardGap, shell,
		bg, cardR, topGlowCSS, cardW, cardEdge,
		sidebar, sidebarDividerRule, sidebarMuted, sidebar, mutedFg,
		newConvCSS.String(), activeRowCSS.String(), composerCSS.String(), bubbleCSS,
		codeBg, codeR, border,
		composer, fg, cardEdge, primary, mutedFg,
		holidayCSS, watermarkCSS, navigatorCSS, titlebarCSS.String(), favCSS.String(), bonusCSS.String(),
		cssStarsRule, ridgeLineCSS, animPropCSS,
		fabDisplay, primary, border, composer, fg, primary,
		cardEdge, composer, fg,
		border, secondary, fg, primary, primary, secondary,
		secondary, fg, border, border,
		st.CustomCSS,
	)

	return out.String()
}
