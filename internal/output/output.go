// Package output renders API data as a table, JSON or YAML.
package output

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"

	"gopkg.in/yaml.v3"
)

// Formats accepted by --output.
const (
	Table = "table"
	JSON  = "json"
	YAML  = "yaml"
)

// ValidateFormat checks an --output value.
func ValidateFormat(f string) error {
	switch f {
	case Table, JSON, YAML:
		return nil
	}
	return fmt.Errorf("invalid output format %q (use table, json or yaml)", f)
}

// Column is a table column. The first key present in a row is used.
type Column struct {
	Header string
	Keys   []string
}

// Col is shorthand for a column.
func Col(header string, keys ...string) Column {
	return Column{Header: header, Keys: keys}
}

// Printer writes command results.
type Printer struct {
	Out    io.Writer
	Format string
	Quiet  bool
}

// Raw writes v as JSON or YAML, or as indented JSON for table format when no
// tabular shape applies.
func (p *Printer) Raw(v any) error {
	switch p.Format {
	case YAML:
		return writeYAML(p.Out, v)
	default:
		return writeJSON(p.Out, v)
	}
}

// List prints rows. raw is what JSON/YAML output contains (usually the full
// API response). In quiet mode only the first column is printed.
func (p *Printer) List(rows []map[string]any, cols []Column, raw any) error {
	if p.Format == JSON || p.Format == YAML {
		return p.Raw(raw)
	}
	if len(cols) == 0 || !anyColumnPresent(rows, cols) {
		cols = AutoColumns(rows, 7)
	}
	if p.Quiet {
		for _, r := range rows {
			if len(cols) > 0 {
				fmt.Fprintln(p.Out, Cell(pick(r, cols[0].Keys)))
			}
		}
		return nil
	}
	if len(rows) == 0 {
		fmt.Fprintln(p.Out, "No results.")
		return nil
	}
	tw := tabwriter.NewWriter(p.Out, 0, 0, 2, ' ', 0)
	headers := make([]string, len(cols))
	for i, c := range cols {
		headers[i] = strings.ToUpper(c.Header)
	}
	fmt.Fprintln(tw, strings.Join(headers, "\t"))
	for _, r := range rows {
		cells := make([]string, len(cols))
		for i, c := range cols {
			cells[i] = sanitize(Cell(pick(r, c.Keys)))
		}
		fmt.Fprintln(tw, strings.Join(cells, "\t"))
	}
	return tw.Flush()
}

// Object prints a single record as KEY/VALUE lines. raw is used for
// JSON/YAML output.
func (p *Printer) Object(obj map[string]any, raw any) error {
	if p.Format == JSON || p.Format == YAML {
		return p.Raw(raw)
	}
	if p.Quiet {
		return nil
	}
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	tw := tabwriter.NewWriter(p.Out, 0, 0, 2, ' ', 0)
	for _, k := range keys {
		fmt.Fprintf(tw, "%s\t%s\n", k, sanitize(Cell(obj[k])))
	}
	return tw.Flush()
}

// Auto picks a representation for an arbitrary value.
func (p *Printer) Auto(v any) error {
	if p.Format == JSON || p.Format == YAML {
		return p.Raw(v)
	}
	if rows := ExtractList(v); rows != nil {
		return p.List(rows, nil, v)
	}
	if m, ok := v.(map[string]any); ok {
		if len(m) == 1 {
			for _, inner := range m {
				if im, ok := inner.(map[string]any); ok {
					return p.Object(im, v)
				}
			}
		}
		return p.Object(m, v)
	}
	return writeJSON(p.Out, v)
}

// ExtractList finds the list of records in a response. Named keys are tried
// first, then the first array of objects at the top level.
func ExtractList(v any, keys ...string) []map[string]any {
	if arr, ok := v.([]any); ok {
		return toRows(arr)
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	for _, k := range keys {
		if arr, ok := m[k].([]any); ok {
			return toRows(arr)
		}
		if obj, ok := m[k].(map[string]any); ok {
			// Some endpoints return an object keyed by id.
			return objectValues(obj)
		}
	}
	names := make([]string, 0, len(m))
	for k := range m {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		if arr, ok := m[k].([]any); ok && len(arr) > 0 {
			if _, isObj := arr[0].(map[string]any); isObj {
				return toRows(arr)
			}
		}
	}
	return nil
}

func objectValues(obj map[string]any) []map[string]any {
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	rows := []map[string]any{}
	for _, k := range keys {
		if r, ok := obj[k].(map[string]any); ok {
			rows = append(rows, r)
		}
	}
	return rows
}

func toRows(arr []any) []map[string]any {
	rows := make([]map[string]any, 0, len(arr))
	for _, x := range arr {
		switch t := x.(type) {
		case map[string]any:
			rows = append(rows, t)
		default:
			rows = append(rows, map[string]any{"value": t})
		}
	}
	return rows
}

// AutoColumns chooses up to max scalar columns, preferring id-like keys.
func AutoColumns(rows []map[string]any, maxCols int) []Column {
	seen := map[string]bool{}
	var keys []string
	for _, r := range rows {
		rk := make([]string, 0, len(r))
		for k, v := range r {
			if isScalar(v) && !seen[k] {
				rk = append(rk, k)
			}
		}
		sort.Strings(rk)
		for _, k := range rk {
			seen[k] = true
			keys = append(keys, k)
		}
	}
	sort.SliceStable(keys, func(i, j int) bool { return rank(keys[i]) < rank(keys[j]) })
	if len(keys) > maxCols {
		keys = keys[:maxCols]
	}
	cols := make([]Column, len(keys))
	for i, k := range keys {
		cols[i] = Col(k, k)
	}
	return cols
}

func rank(k string) int {
	switch k {
	case "id":
		return 0
	case "name", "domain", "subject", "title":
		return 1
	case "status":
		return 2
	}
	return 3
}

func anyColumnPresent(rows []map[string]any, cols []Column) bool {
	if len(rows) == 0 {
		return true
	}
	for _, r := range rows {
		for _, c := range cols {
			for _, k := range c.Keys {
				if _, ok := r[k]; ok {
					return true
				}
			}
		}
	}
	return false
}

func pick(r map[string]any, keys []string) any {
	for _, k := range keys {
		if v, ok := lookup(r, k); ok && v != nil && v != "" {
			return v
		}
	}
	return nil
}

// lookup supports dotted paths such as "client.email".
func lookup(r map[string]any, key string) (any, bool) {
	cur := any(r)
	for _, part := range strings.Split(key, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		cur, ok = m[part]
		if !ok {
			return nil, false
		}
	}
	return cur, true
}

// Lookup is the exported form of lookup.
func Lookup(r map[string]any, key string) any {
	v, _ := lookup(r, key)
	return v
}

func isScalar(v any) bool {
	switch v.(type) {
	case nil, string, float64, bool, json.Number, int, int64:
		return true
	}
	return false
}

// Cell formats a value for a table cell.
func Cell(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case float64:
		if t == float64(int64(t)) {
			return strconv.FormatInt(int64(t), 10)
		}
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(t)
	default:
		b, err := json.Marshal(t)
		if err != nil {
			return fmt.Sprint(t)
		}
		s := string(b)
		if len(s) > 60 {
			s = s[:57] + "..."
		}
		return s
	}
}

func sanitize(s string) string {
	return strings.NewReplacer("\t", " ", "\n", " ", "\r", " ").Replace(s)
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

func writeYAML(w io.Writer, v any) error {
	enc := yaml.NewEncoder(w)
	enc.SetIndent(2)
	if err := enc.Encode(v); err != nil {
		return err
	}
	return enc.Close()
}
