package components

import (
	"github.com/harbr/tui/internal/styles"
	"strings"
)

func HelpOverlay(width int) string {
	// Keep this concise; keystrip remains the primary affordance.
	rows := []string{
		styles.TextFgBright("help"),
		"",
		keyRow("tab", "cycle screens"),
		keyRow("1/2/3", "jump to apps/queue/domains"),
		keyRow("?", "toggle help"),
		keyRow("q", "quit"),
		"",
		styles.TextMuted("apps: ↑↓ navigate · enter select · L logs · e env · r redeploy"),
	}

	body := strings.Join(rows, "\n")
	boxW := width
	if boxW > 72 {
		boxW = 72
	}
	return styles.HelpBox.Width(boxW).Render(body)
}

func keyRow(k, desc string) string {
	return styles.HelpKey.Render(k) + styles.HelpDesc.Render("  "+desc)
}
