package ui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/buzzqw/radioplayer/internal/models"
	"github.com/buzzqw/radioplayer/internal/player"
	"github.com/buzzqw/radioplayer/internal/theme"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

var currentAppliedTheme string

func applyTheme(themeName string) {
	if themeName == "" {
		themeName = theme.Default
	}
	if themeName == currentAppliedTheme {
		return
	}
	currentAppliedTheme = themeName
	resetMemo()

	switch themeName {
	case "nord":
		colCyan = lipgloss.Color("#88C0D0")
		colViolet = lipgloss.Color("#B48EAD")
		colEmerald = lipgloss.Color("#A3BE8C")
		colAmber = lipgloss.Color("#EBCB8B")
		colRose = lipgloss.Color("#BF616A")
		colSlate = lipgloss.Color("#616E88")
		colBorder = lipgloss.Color("#4C566A")
		colSelect = lipgloss.Color("#3B4252")
		colWhite = lipgloss.Color("#ECEFF4")
		colMuted = lipgloss.Color("#D8DEE9")
	case "gruvbox":
		colCyan = lipgloss.Color("#83A598")
		colViolet = lipgloss.Color("#D3869B")
		colEmerald = lipgloss.Color("#B8BB26")
		colAmber = lipgloss.Color("#FABD2F")
		colRose = lipgloss.Color("#FB4934")
		colSlate = lipgloss.Color("#928374")
		colBorder = lipgloss.Color("#504945")
		colSelect = lipgloss.Color("#3C3836")
		colWhite = lipgloss.Color("#EBDBB2")
		colMuted = lipgloss.Color("#BDAE93")
	case "emerald":
		colCyan = lipgloss.Color("#2DD4BF")
		colViolet = lipgloss.Color("#818CF8")
		colEmerald = lipgloss.Color("#4ADE80")
		colAmber = lipgloss.Color("#FACC15")
		colRose = lipgloss.Color("#F43F5E")
		colSlate = lipgloss.Color("#6B7280")
		colBorder = lipgloss.Color("#1F2937")
		colSelect = lipgloss.Color("#064E3B")
		colWhite = lipgloss.Color("#F9FAFB")
		colMuted = lipgloss.Color("#9CA3AF")
	case "contrast":
		colCyan = lipgloss.Color("#7DD3FC")
		colViolet = lipgloss.Color("#C4B5FD")
		colEmerald = lipgloss.Color("#6EE7B7")
		colAmber = lipgloss.Color("#FDE047")
		colRose = lipgloss.Color("#FDA4AF")
		colSlate = lipgloss.Color("#CBD5E1")
		colBorder = lipgloss.Color("#64748B")
		colSelect = lipgloss.Color("#1E3A8A")
		colWhite = lipgloss.Color("#FFFFFF")
		colMuted = lipgloss.Color("#E2E8F0")
	default: // "cyber"
		colCyan = lipgloss.Color("#38BDF8")
		colViolet = lipgloss.Color("#A78BFA")
		colEmerald = lipgloss.Color("#34D399")
		colAmber = lipgloss.Color("#FBBF24")
		colRose = lipgloss.Color("#FB7185")
		colSlate = lipgloss.Color("#64748B")
		colBorder = lipgloss.Color("#334155")
		colSelect = lipgloss.Color("#312E81")
		colWhite = lipgloss.Color("#F8FAFC")
		colMuted = lipgloss.Color("#94A3B8")
	}

	stBrand = lipgloss.NewStyle().Foreground(lipgloss.Color("#0F172A")).Background(colCyan).Bold(true).Padding(0, 1)
	stVerPill = lipgloss.NewStyle().Foreground(colCyan).Bold(true)
	stCyanBold = lipgloss.NewStyle().Foreground(colCyan).Bold(true)
	stCyan = lipgloss.NewStyle().Foreground(colCyan)
	stVioletBold = lipgloss.NewStyle().Foreground(colViolet).Bold(true)
	stViolet = lipgloss.NewStyle().Foreground(colViolet)
	stEmeraldBold = lipgloss.NewStyle().Foreground(colEmerald).Bold(true)
	stEmerald = lipgloss.NewStyle().Foreground(colEmerald)
	stAmberBold = lipgloss.NewStyle().Foreground(colAmber).Bold(true)
	stAmber = lipgloss.NewStyle().Foreground(colAmber)
	stRoseBold = lipgloss.NewStyle().Foreground(colRose).Bold(true)
	stRose = lipgloss.NewStyle().Foreground(colRose)
	stWhiteBold = lipgloss.NewStyle().Foreground(colWhite).Bold(true)
	stWhite = lipgloss.NewStyle().Foreground(colWhite)
	stMuted = lipgloss.NewStyle().Foreground(colMuted)
	stDim = lipgloss.NewStyle().Foreground(colSlate)
	stDimItalic = lipgloss.NewStyle().Foreground(colSlate).Italic(true)

	stPillLive = lipgloss.NewStyle().Foreground(lipgloss.Color("#052E16")).Background(colEmerald).Bold(true).Padding(0, 1)
	stPillPaused = lipgloss.NewStyle().Foreground(lipgloss.Color("#451A03")).Background(colAmber).Bold(true).Padding(0, 1)
	stPillStop = lipgloss.NewStyle().Foreground(lipgloss.Color("#4C0519")).Background(colRose).Bold(true).Padding(0, 1)
	stPillRec = lipgloss.NewStyle().Foreground(colWhite).Background(lipgloss.Color("#E11D48")).Bold(true).Padding(0, 1)
	stKeyCap = lipgloss.NewStyle().Foreground(colCyan).Background(lipgloss.Color("#1E293B")).Bold(true).Padding(0, 1)
	stSelectRow = lipgloss.NewStyle().Foreground(colWhite).Background(colSelect).Bold(true)
	stTagBadge = lipgloss.NewStyle().Foreground(colViolet).Background(lipgloss.Color("#1E1B4B")).Padding(0, 1)
	rebuildEQCache()
}

func (m Model) renderEditor(snap player.Snapshot) string {
	ed := snap.Editor

	innerW := maxInt(20, m.width-4)
	bodyH := maxInt(8, m.height-4)

	renderField := func(idx int, label, val string, cursor int) string {
		prefix := "  "
		lblStyle := stMuted
		focused := ed.FocusField == idx
		if focused {
			prefix = "▸ "
			lblStyle = stCyanBold
		}
		avail := maxInt(4, innerW-12)
		var valStr string
		if focused {
			r := []rune(val)
			if cursor < 0 {
				cursor = 0
			}
			if cursor > len(r) {
				cursor = len(r)
			}
			// Insert a visible cursor without changing the underlying value.
			seq := make([]rune, 0, len(r)+1)
			seq = append(seq, r[:cursor]...)
			seq = append(seq, '▏')
			seq = append(seq, r[cursor:]...)

			availSeq := avail
			startPos := 0
			if cursor > avail-2 {
				startPos = cursor - (avail - 2)
			}
			prefixDots := ""
			if startPos > 0 {
				prefixDots = stDim.Render("…")
				availSeq = maxInt(2, avail-1)
				if cursor-startPos >= availSeq {
					startPos = cursor - availSeq + 1
				}
			}
			endPos := minInt(len(seq), startPos+availSeq)
			var b strings.Builder
			b.WriteString(prefixDots)
			for i := startPos; i < endPos; i++ {
				if i == cursor {
					b.WriteString(stCyanBold.Render(string(seq[i])))
				} else {
					b.WriteString(stWhiteBold.Render(string(seq[i])))
				}
			}
			valStr = b.String()
		} else {
			valStr = stWhite.Render(truncateDisplay(val, avail))
		}
		line := prefix + lblStyle.Render(padRightTo(label+":", 9)) + " " + valStr
		return ansi.Truncate(line, innerW, "…")
	}

	titleText := "➕ Nuova Stazione M3U"
	if ed.IsEdit {
		titleText = "✏️  Modifica Stazione"
	}

	var lines []string
	lines = append(lines, "")
	lines = append(lines, renderField(0, "Nome", ed.Name, ed.Cursor))
	lines = append(lines, "")
	lines = append(lines, renderField(1, "URL", ed.URL, ed.Cursor))
	lines = append(lines, "")
	lines = append(lines, renderField(2, "Gruppo", ed.Group, ed.Cursor))
	lines = append(lines, "")
	if ed.Error != "" {
		lines = append(lines, "  "+stRoseBold.Render("❌ "+ed.Error))
	} else {
		lines = append(lines, "  "+stDim.Render("←/→ Home/End cursore  •  Tab/↑/↓ campo  •  Ctrl+U pulisci  •  Invio salva  •  Esc annulla"))
	}

	return strings.Join([]string{
		m.renderHeader(snap),
		renderTitledBox(stCyanBold.Render(titleText), strings.Join(lines, "\n"), colCyan, m.width, bodyH),
		m.renderFooter(),
	}, "\n")
}

func (m Model) renderPlaylists(snap player.Snapshot) string {
	bodyH := maxInt(5, m.height-4)
	nVisible := maxInt(1, bodyH-2)
	choices := snap.PlaylistChoices
	start := maxInt(0, snap.PlaylistOverlayIdx-nVisible/2)
	if start+nVisible > len(choices) {
		start = maxInt(0, len(choices)-nVisible)
	}
	end := minInt(len(choices), start+nVisible)

	innerW := maxInt(16, m.width-4)
	var rows []string
	for i := start; i < end; i++ {
		p := choices[i]
		marker := "  "
		if i == snap.PlaylistOverlayIdx {
			marker = "▸ "
		}
		label := fmt.Sprintf(" %s %-28s  %s", marker, truncateDisplay(filepath.Base(p), 28), filepath.Dir(p))
		label = ansi.Truncate(label, innerW, "…")
		if i == snap.PlaylistOverlayIdx {
			rows = append(rows, stSelectRow.Render(label))
		} else {
			rows = append(rows, stCyan.Render(label))
		}
	}

	title := stVioletBold.Render("📂 Seleziona Playlist M3U") + "  " + stDim.Render("(↑/↓, Click, Invio, Esc)")
	if len(choices) > nVisible {
		title += "  " + stDim.Render(fmt.Sprintf("[%d–%d di %d]", start+1, end, len(choices)))
	}
	return strings.Join([]string{
		m.renderHeader(snap),
		renderTitledBox(title, strings.Join(rows, "\n"), colViolet, m.width, bodyH),
		m.renderFooter(),
	}, "\n")
}

func (m Model) renderAudioDevices(snap player.Snapshot) string {
	bodyH := maxInt(5, m.height-4)
	nVisible := maxInt(1, bodyH-2)
	choices := snap.AudioDeviceChoices
	start := maxInt(0, snap.AudioDevOverlayIdx-nVisible/2)
	if start+nVisible > len(choices) {
		start = maxInt(0, len(choices)-nVisible)
	}
	end := minInt(len(choices), start+nVisible)

	innerW := maxInt(16, m.width-4)
	var rows []string
	for i := start; i < end; i++ {
		d := choices[i]
		marker := "  "
		if i == snap.AudioDevOverlayIdx {
			marker = "▸ "
		}
		activeMark := " "
		if d.ID == snap.AudioOutputDev || (snap.AudioOutputDev == "" && d.ID == "auto") {
			activeMark = "✓"
		}
		line := fmt.Sprintf(" %s%s %-36s  %s", marker, activeMark, truncateDisplay(d.Description, 36), d.ID)
		line = ansi.Truncate(line, innerW, "…")
		if i == snap.AudioDevOverlayIdx {
			rows = append(rows, stSelectRow.Render(line))
		} else {
			rows = append(rows, stCyan.Render(line))
		}
	}

	title := stEmeraldBold.Render("🔈 Dispositivo Audio MPV") + "  " + stDim.Render("(↑/↓, Invio, Esc)")
	if len(choices) > nVisible {
		title += "  " + stDim.Render(fmt.Sprintf("[%d–%d di %d]", start+1, end, len(choices)))
	}
	return strings.Join([]string{
		m.renderHeader(snap),
		renderTitledBox(title, strings.Join(rows, "\n"), colEmerald, m.width, bodyH),
		m.renderFooter(),
	}, "\n")
}

// renderUpdate shows the update dialog: current/latest version, download
// progress and the available actions.
func (m Model) renderUpdate(snap player.Snapshot) string {
	bodyH := maxInt(10, m.height-4)
	innerW := maxInt(20, m.width-4)

	spinnerFrames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	spin := spinnerFrames[0]
	if !m.noAnimation {
		spin = spinnerFrames[int(m.nowTime().UnixMilli()/125)%len(spinnerFrames)]
	}

	var lines []string
	lines = append(lines, " "+stDim.Render("Versione installata:")+"  "+stWhiteBold.Render("v"+models.Version))
	lines = append(lines, " "+stDim.Render("Nuova versione:     ")+"  "+stAmberBold.Render(snap.UpdateVersion))
	lines = append(lines, "")

	switch {
	case snap.UpdateBusy:
		barW := 24
		filled := snap.UpdateProgress * barW / 100
		bar := stEmeraldBold.Render(strings.Repeat("█", filled)) + stDim.Render(strings.Repeat("░", barW-filled))
		lines = append(lines, " "+stAmberBold.Render(spin+" Scaricando...")+" "+stWhiteBold.Render(fmt.Sprintf("%3d%%", snap.UpdateProgress))+"  "+bar)
		lines = append(lines, " "+stDimItalic.Render("Il binario viene verificato con SHA-256 e sostituito in modo atomico."))
	case snap.UpdateDone:
		lines = append(lines, " "+stEmeraldBold.Render("✅ "+snap.UpdateStatus))
		lines = append(lines, " "+stDimItalic.Render("La nuova versione sarà attiva al prossimo avvio."))
	case snap.UpdateError != "":
		lines = append(lines, " "+stRoseBold.Render("❌ "+snap.UpdateError))
		lines = append(lines, " "+stDim.Render("Puoi riprovare oppure aprire la pagina della release nel browser."))
	case snap.UpdateStatus != "":
		lines = append(lines, " "+stCyan.Render("ℹ️  "+snap.UpdateStatus))
	}

	lines = append(lines, "")
	lines = append(lines, " "+stDim.Render(strings.Repeat("─", minInt(innerW-2, 48))))
	lines = append(lines, "")

	options := []string{"Scarica e installa", "Apri pagina release", "Ignora questa versione", "Chiudi"}
	if snap.UpdateDone {
		options = []string{"Esci ora (riavvia)", "Chiudi"}
	}
	for i, opt := range options {
		marker := "  "
		line := " " + marker + opt
		if snap.UpdateBusy {
			line = stDim.Render(line)
		} else if i == snap.UpdateSelectedIdx {
			line = stSelectRow.Render(padRightTo(" ▸ "+opt, innerW-2))
		} else {
			line = stCyan.Render(line)
		}
		lines = append(lines, line)
	}

	hint := stCyanBold.Render("↑/↓") + " Naviga  " + stCyanBold.Render("↵") + " Conferma  " + stCyanBold.Render("Esc") + " Chiudi"
	lines = append(lines, "")
	lines = append(lines, " "+ansi.Truncate(stDim.Render(hint), innerW, "…"))

	return strings.Join([]string{
		m.renderHeader(snap),
		renderTitledBox(stAmberBold.Render("⬆️  Aggiornamento")+"  "+stDim.Render("(↑/↓, Invio, Esc)"), strings.Join(lines, "\n"), colAmber, m.width, bodyH),
		m.renderFooter(),
	}, "\n")
}
