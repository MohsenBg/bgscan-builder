// Package ui writes the builder's console output to a single stream.
package ui

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/fatih/color"
)

// UI writes log output and status markers to a single stream, using color
// only when w is a real terminal.
type UI struct {
	w     io.Writer
	fancy bool

	logger *slog.Logger
	level  *slog.LevelVar
}

var (
	cCyan   = color.New(color.FgHiCyan)
	cGreen  = color.New(color.FgHiGreen)
	cRed    = color.New(color.FgHiRed)
	cYellow = color.New(color.FgHiYellow)
	cDim    = color.New(color.Faint)
	cBold   = color.New(color.Bold)
)

// New binds a UI to w (usually os.Stderr). Non-terminal writers get plain
// text without color, which keeps CI logs clean.
func New(w io.Writer) *UI {
	if w == nil {
		w = os.Stderr
	}

	u := &UI{w: w}
	u.fancy = isTerminal(w)
	color.NoColor = !u.fancy

	u.level = new(slog.LevelVar)
	u.level.Set(slog.LevelInfo)
	u.logger = slog.New(newConsoleHandler(u.w, u.level))
	return u
}

// Fancy reports whether color output is enabled.
func (u *UI) Fancy() bool { return u.fancy }

// SetLevel adjusts the minimum log level that gets emitted.
func (u *UI) SetLevel(l slog.Level) { u.level.Set(l) }

// brandArt is the compact terminal wordmark shown at process start.
var brandArt = []string{
	" ██████╗  ██████╗    ███████╗ ██████╗ █████╗ ███╗   ██╗",
	" ██╔══██╗██╔════╝    ██╔════╝██╔════╝██╔══██╗████╗  ██║",
	" ██████╔╝██║  ███╗   ███████╗██║     ███████║██╔██╗ ██║",
	" ██╔══██╗██║   ██║   ╚════██║██║     ██╔══██║██║╚██╗██║",
	" ██████╔╝╚██████╔╝   ███████║╚██████╗██║  ██║██║ ╚████║",
	" ╚═════╝  ╚═════╝    ╚══════╝ ╚═════╝╚═╝  ╚═╝╚═╝  ╚═══╝",
}

// Brand prints the startup wordmark.
func (u *UI) Brand(version, subtitle string) {
	u.writeLine("")
	for _, line := range brandArt {
		u.writeLine(cCyan.Sprint(line))
	}
	u.Muted(fmt.Sprintf("  bgscan-builder · %s · %s", subtitle, version))
	u.writeLine("")
}

// Section starts a new stage of the output.
func (u *UI) Section(title string) {
	u.writeLine("")
	u.writeLine(fmt.Sprintf("%s %s", cCyan.Sprint("→"), cBold.Sprint(title)))
}

// Row prints a label/value line.
func (u *UI) Row(label, value string) {
	u.writeLine(fmt.Sprintf("   %s%s", cDim.Sprintf("%-16s", label), cBold.Sprint(value)))
}

// Muted prints a dim secondary line.
func (u *UI) Muted(msg string) { u.writeLine(cDim.Sprint(msg)) }

// Summary prints a status table.
func (u *UI) Summary(title string, rows []Row) {
	if len(rows) == 0 {
		return
	}

	width := 0
	for _, r := range rows {
		if len(r.Target) > width {
			width = len(r.Target)
		}
	}
	if width < len(title)+2 {
		width = len(title) + 2
	}

	u.writeLine("")
	u.writeLine(cDim.Sprintf("── %s %s", strings.ToUpper(title), strings.Repeat("─", 4)))
	for _, r := range rows {
		mark := "●"
		status := cDim.Sprint(r.Status)
		if r.OK {
			mark = cGreen.Sprint("✓")
			status = cGreen.Sprint(r.Status)
		}
		u.writeLine(fmt.Sprintf("  %-*s  %s  %s", width, r.Target, mark, status))
	}
	u.writeLine(cDim.Sprintf("── %s", strings.Repeat("─", 4)))
}

// Row is one Summary entry.
type Row struct {
	Target string
	Status string
	OK     bool
}

func (u *UI) Info(msg string, args ...any)  { u.logger.Info(msg, args...) }
func (u *UI) Debug(msg string, args ...any) { u.logger.Debug(msg, args...) }
func (u *UI) Warn(msg string, args ...any)  { u.logger.Warn(msg, args...) }
func (u *UI) Error(msg string, args ...any) { u.logger.Error(msg, args...) }

// Success prints a completed-stage marker.
func (u *UI) Success(msg string) {
	u.writeLine(fmt.Sprintf("%s %s", cGreen.Sprint("✓"), msg))
}

// Fail prints an error marker and message.
func (u *UI) Fail(msg string) {
	u.writeLine(fmt.Sprintf("%s %s", cRed.Sprint("✗"), msg))
}

func (u *UI) writeLine(l string) {
	_, _ = io.WriteString(u.w, l+"\n")
}

// isTerminal reports whether w is a character device.
func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	st, err := f.Stat()
	if err != nil {
		return false
	}
	return st.Mode()&os.ModeCharDevice != 0
}
