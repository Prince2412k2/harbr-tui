package styles

import (
	"regexp"

	"github.com/charmbracelet/lipgloss"
)

// Color tokens (locked; see refs/tui.md)
const (
	ColorBg       = "#0e0e0c"
	ColorBg2      = "#161613"
	ColorBg3      = "#1e1e1a"
	ColorLine     = "#2a2a26"
	ColorLine2    = "#3a3a36"
	ColorDim      = "#4a4a44"
	ColorMuted    = "#6e6e66"
	ColorFg       = "#c8c4b4"
	ColorFgBright = "#eae6d8"
	ColorFgDim    = "#8a8878"
	ColorGreen    = "#4ade80"
	ColorGreenDim = "#166534"
	ColorAmber    = "#fbbf24"
	ColorAmberDim = "#92400e"
	ColorRed      = "#f87171"
	ColorRedDim   = "#7f1d1d"
	ColorBlue     = "#60a5fa"
	ColorBlueDim  = "#1e3a5f"
	ColorPurple   = "#a78bfa"
	ColorCyan     = "#67e8f9"
	ColorSel      = "#2a3a4a"
	ColorSelBdr   = "#3a6a9a"
)

var (
	Bg       = lipgloss.Color(ColorBg)
	Bg2      = lipgloss.Color(ColorBg2)
	Bg3      = lipgloss.Color(ColorBg3)
	Line     = lipgloss.Color(ColorLine)
	Line2    = lipgloss.Color(ColorLine2)
	Dim      = lipgloss.Color(ColorDim)
	Muted    = lipgloss.Color(ColorMuted)
	Fg       = lipgloss.Color(ColorFg)
	FgBright = lipgloss.Color(ColorFgBright)
	FgDim    = lipgloss.Color(ColorFgDim)
	Green    = lipgloss.Color(ColorGreen)
	GreenDim = lipgloss.Color(ColorGreenDim)
	Amber    = lipgloss.Color(ColorAmber)
	AmberDim = lipgloss.Color(ColorAmberDim)
	Red      = lipgloss.Color(ColorRed)
	RedDim   = lipgloss.Color(ColorRedDim)
	Blue     = lipgloss.Color(ColorBlue)
	BlueDim  = lipgloss.Color(ColorBlueDim)
	Purple   = lipgloss.Color(ColorPurple)
	Cyan     = lipgloss.Color(ColorCyan)
	Sel      = lipgloss.Color(ColorSel)
	SelBdr   = lipgloss.Color(ColorSelBdr)
)

const SidebarWidth = 30

var (
	TopBar       = lipgloss.NewStyle().Background(Bg2).Padding(0, 1)
	TopBarBorder = lipgloss.NewStyle().BorderBottom(true).BorderStyle(lipgloss.NormalBorder()).BorderForeground(Line2)
	Logo         = lipgloss.NewStyle().Foreground(FgBright).Background(Bg2).Bold(true)
	TabActive    = lipgloss.NewStyle().Foreground(FgBright).Background(Bg3).Padding(0, 1)
	TabInactive  = lipgloss.NewStyle().Foreground(Dim).Background(Bg2).Padding(0, 1)
	KeyStrip     = lipgloss.NewStyle().Background(Bg2).BorderTop(true).BorderStyle(lipgloss.NormalBorder()).BorderForeground(Line2).Padding(0, 1)

	BodyFill = lipgloss.NewStyle().Background(Bg)

	Sidebar = lipgloss.NewStyle().Background(Bg).Width(SidebarWidth - 1).BorderRight(true).BorderStyle(lipgloss.NormalBorder()).BorderForeground(Line2)

	SectionHead = lipgloss.NewStyle().Background(Bg2).Foreground(Dim).Padding(0, 1).BorderBottom(true).BorderStyle(lipgloss.NormalBorder()).BorderForeground(Line2)

	RowNormal = lipgloss.NewStyle().Background(Bg).Padding(0, 1)
	RowSub    = lipgloss.NewStyle().Background(Bg).Foreground(Muted).Padding(0, 1)

	RowSelected    = lipgloss.NewStyle().Background(Sel).Padding(0, 1).BorderLeft(true).BorderStyle(lipgloss.ThickBorder()).BorderForeground(SelBdr)
	RowSelectedSub = lipgloss.NewStyle().Background(Sel).Foreground(Muted).Padding(0, 1).BorderLeft(true).BorderStyle(lipgloss.ThickBorder()).BorderForeground(SelBdr)

	Pane = lipgloss.NewStyle().Background(Bg)

	HelpBox  = lipgloss.NewStyle().Background(Bg).Border(lipgloss.NormalBorder()).BorderForeground(SelBdr).Padding(1, 2)
	HelpKey  = lipgloss.NewStyle().Foreground(Cyan).Background(Bg).Bold(true)
	HelpDesc = lipgloss.NewStyle().Foreground(Muted).Background(Bg)

	InputBox = lipgloss.NewStyle().Background(Bg3).Border(lipgloss.NormalBorder()).BorderForeground(Line2).Padding(0, 1)
	Button   = lipgloss.NewStyle().Background(Bg3).Foreground(FgBright).Border(lipgloss.NormalBorder()).BorderForeground(SelBdr).Padding(0, 2)
	ErrText  = lipgloss.NewStyle().Foreground(Red).Background(Bg)

	LoginLogo    = lipgloss.NewStyle().Foreground(FgBright).Background(Bg).Bold(true)
	LoginTitle   = lipgloss.NewStyle().Foreground(FgBright).Background(Bg)
	LoginDivider = lipgloss.NewStyle().Foreground(Line2).Background(Bg)
)

func TextFg(s string) string { return lipgloss.NewStyle().Foreground(Fg).Background(Bg).Render(s) }
func TextFgBright(s string) string {
	return lipgloss.NewStyle().Foreground(FgBright).Background(Bg).Render(s)
}
func TextMuted(s string) string {
	return lipgloss.NewStyle().Foreground(Muted).Background(Bg).Render(s)
}
func TextDim(s string) string { return lipgloss.NewStyle().Foreground(Dim).Background(Bg).Render(s) }

var hexRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func IsValidHex(s string) bool {
	return hexRe.MatchString(s)
}
