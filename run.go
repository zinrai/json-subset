package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
)

const (
	exitSuccess = 0
	exitFailure = 1
	exitError   = 2
)

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) != 2 {
		fmt.Fprintf(stderr, "Usage: json-subset <subset.json> <superset.json>\n")
		fmt.Fprintf(stderr, "\nCheck if the first JSON is a subset of the second JSON.\n")
		fmt.Fprintf(stderr, "Arrays are compared as multisets (order is ignored, duplicates count).\n")
		return exitError
	}

	subsetFile := args[0]
	supersetFile := args[1]

	subsetData, err := loadJSON(subsetFile)
	if err != nil {
		fmt.Fprintf(stderr, "Error loading %s: %v\n", subsetFile, err)
		return exitError
	}

	supersetData, err := loadJSON(supersetFile)
	if err != nil {
		fmt.Fprintf(stderr, "Error loading %s: %v\n", supersetFile, err)
		return exitError
	}

	paths := mismatches(subsetData, supersetData)

	if len(paths) == 0 {
		fmt.Fprintln(stdout, "OK: First JSON is a subset of second JSON.")
		return exitSuccess
	}

	fmt.Fprintln(stderr, "FAIL: First JSON is not a subset of second JSON.")
	fmt.Fprintln(stderr, "")
	fmt.Fprint(stderr, formatDiff(subsetData, paths))
	return exitFailure
}

func loadJSON(filename string) (interface{}, error) {
	var data []byte
	var err error

	if filename == "-" {
		data, err = io.ReadAll(os.Stdin)
		if err != nil {
			return nil, err
		}
	} else {
		data, err = os.ReadFile(filename)
		if err != nil {
			return nil, err
		}
	}

	return decodeJSON(data)
}

// UseNumber, not float64: integers above 2^53 would round, so distinct
// IDs would compare equal.
func decodeJSON(data []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("unexpected data after the JSON value")
	}
	return v, nil
}
