package output

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/charmbracelet/lipgloss"
)

const (
	FormatTable = "table"
	FormatJSON  = "json"
)

type Writer struct {
	w      io.Writer
	format string
	color  bool
}

func NewWriter(w io.Writer, format string) *Writer {
	return &Writer{w: w, format: normalizeFormat(format), color: colorEnabled()}
}

func normalizeFormat(f string) string {
	switch strings.ToLower(strings.TrimSpace(f)) {
	case "", "table", "text":
		return FormatTable
	case "json":
		return FormatJSON
	default:
		return strings.ToLower(f)
	}
}

func colorEnabled() bool {
	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		return false
	}
	return true
}

func (w *Writer) Format() string { return w.format }

func (w *Writer) Table(headers []string, rows [][]string, jsonValue any) error {
	if w.format == FormatJSON {
		return w.JSON(jsonValue)
	}
	tw := tabwriter.NewWriter(w.w, 0, 0, 2, ' ', 0)
	headerStyle := lipgloss.NewStyle().Bold(true)
	hdrs := make([]string, len(headers))
	for i, h := range headers {
		if w.color {
			hdrs[i] = headerStyle.Render(h)
		} else {
			hdrs[i] = h
		}
	}
	fmt.Fprintln(tw, strings.Join(hdrs, "\t"))
	for _, r := range rows {
		fmt.Fprintln(tw, strings.Join(r, "\t"))
	}
	return tw.Flush()
}

func (w *Writer) JSON(v any) error {
	enc := json.NewEncoder(w.w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func (w *Writer) KeyValue(pairs [][2]string) error {
	if w.format == FormatJSON {
		m := map[string]string{}
		for _, p := range pairs {
			m[p[0]] = p[1]
		}
		return w.JSON(m)
	}
	tw := tabwriter.NewWriter(w.w, 0, 0, 2, ' ', 0)
	keyStyle := lipgloss.NewStyle().Faint(true)
	for _, p := range pairs {
		k := p[0]
		if w.color {
			k = keyStyle.Render(k)
		}
		fmt.Fprintf(tw, "%s\t%s\n", k, p[1])
	}
	return tw.Flush()
}
