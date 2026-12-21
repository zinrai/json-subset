package main

import (
	"fmt"
	"strings"
)

type renderer struct {
	sb     strings.Builder
	marked map[string]bool
}

func formatDiff(sub any, paths []string) string {
	r := &renderer{marked: make(map[string]bool, len(paths))}
	for _, p := range paths {
		r.marked[p] = true
	}
	r.render(sub, "", "", "", 0, false)
	return r.sb.String()
}

func (r *renderer) render(value any, path, label, trailer string, depth int, inMarked bool) {
	inMarked = inMarked || r.marked[path]
	line := func(s string) {
		prefix := " "
		if inMarked {
			prefix = "-"
		}
		r.sb.WriteString(prefix + strings.Repeat("  ", depth) + s + "\n")
	}

	switch v := value.(type) {
	case map[string]any:
		keys := sortedKeys(v)
		line(label + "{")
		for n, key := range keys {
			r.render(v[key], path+objectKey(key), fmt.Sprintf("%q: ", key), comma(n, len(keys)), depth+1, inMarked)
		}
		line("}" + trailer)
	case []any:
		line(label + "[")
		for n, elem := range v {
			r.render(elem, path+arrayKey(n), "", comma(n, len(v)), depth+1, inMarked)
		}
		line("]" + trailer)
	default:
		line(label + formatScalar(v) + trailer)
	}
}

func comma(n, length int) string {
	if n == length-1 {
		return ""
	}
	return ","
}

func formatScalar(value any) string {
	switch v := value.(type) {
	case string:
		return fmt.Sprintf("%q", v)
	case float64:
		if v == float64(int64(v)) {
			return fmt.Sprintf("%.0f", v)
		}
		return fmt.Sprintf("%v", v)
	case nil:
		return "null"
	default:
		return fmt.Sprintf("%v", v)
	}
}
