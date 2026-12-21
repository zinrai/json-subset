package main

import (
	"fmt"
	"sort"
)

func contains(sub, sup any) bool {
	return len(mismatches(sub, sup)) == 0
}

func mismatches(sub, sup any) []string {
	return mismatchesAt(sub, sup, "")
}

func mismatchesAt(sub, sup any, path string) []string {
	switch s := sub.(type) {
	case map[string]any:
		t, ok := sup.(map[string]any)
		if !ok {
			return []string{path}
		}
		return objectMismatches(s, t, path)
	case []any:
		t, ok := sup.([]any)
		if !ok {
			return []string{path}
		}
		return arrayMismatches(s, t, path)
	}
	// == on interfaces, not reflect.DeepEqual: sub is a scalar here, so
	// the comparison never meets two uncomparable values.
	if sub == sup {
		return nil
	}
	return []string{path}
}

func objectMismatches(sub, sup map[string]any, path string) []string {
	var paths []string
	for _, key := range sortedKeys(sub) {
		child := path + objectKey(key)
		v, ok := sup[key]
		if !ok {
			paths = append(paths, child)
			continue
		}
		paths = append(paths, mismatchesAt(sub[key], v, child)...)
	}
	return paths
}

// Order ignored, not compared: checking a few entries of a long array
// should not require listing their neighbours.
// Unmatched elements are reported whole, not diffed against some element
// of sup: which element they were meant to match is unknown.
func arrayMismatches(sub, sup []any, path string) []string {
	var paths []string
	for _, i := range unmatched(sub, sup) {
		paths = append(paths, path+arrayKey(i))
	}
	return paths
}

// Maximum matching, not first fit: objects match partially, so {"a":1}
// taken by {"a":1,"b":2} first would leave {"a":1,"b":2} with nothing,
// although swapping the two pairs matches both.
func unmatched(sub, sup []any) []int {
	fits := make([][]bool, len(sub))
	for i := range sub {
		fits[i] = make([]bool, len(sup))
		for j := range sup {
			fits[i][j] = contains(sub[i], sup[j])
		}
	}

	partner := make([]int, len(sup))
	for j := range partner {
		partner[j] = -1
	}

	var missing []int
	for i := range sub {
		seen := make([]bool, len(sup))
		if !augment(i, fits, partner, seen) {
			missing = append(missing, i)
		}
	}
	return missing
}

func augment(i int, fits [][]bool, partner []int, seen []bool) bool {
	for j, ok := range fits[i] {
		if !ok || seen[j] {
			continue
		}
		seen[j] = true
		if partner[j] == -1 || augment(partner[j], fits, partner, seen) {
			partner[j] = i
			return true
		}
	}
	return false
}

// %q, not the bare name: the object key "0" would otherwise share its
// path with the array index 0.
func objectKey(name string) string { return fmt.Sprintf("[%q]", name) }
func arrayKey(i int) string        { return fmt.Sprintf("[%d]", i) }

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
