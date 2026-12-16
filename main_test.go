package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestProcess(t *testing.T) {

	for _, v := range processCases {
		t.Run(v.name, func(t *testing.T) {
			var buf bytes.Buffer
			var bufErr bytes.Buffer

			reader := strings.NewReader(v.input)

			err := process(reader, &buf, &bufErr)

			if (err != nil) != v.wantErr {
				t.Errorf("process() error = %v, wantErr %v", err, v.wantErr)
			}

			if v.wantOut != buf.String() {
				t.Errorf("out = %q, want %q", buf.String(), v.wantOut)
			}

			if v.wantWarnings != strings.Count(bufErr.String(), "\n") {
				t.Errorf("warnings = %q, want %d", bufErr.String(), v.wantWarnings)
			}

		})
	}

}

func TestProcessFile(t *testing.T) {
	filename := "testdata/invoices.csv"
	file, err := os.Open(filename)

	var buf bytes.Buffer
	var bufErr bytes.Buffer

	if err != nil {
		t.Fatal("failed to open file", err)
	}
	defer file.Close()

	err = process(file, &buf, &bufErr)

	if err != nil {
		os.Stderr.Write([]byte(err.Error()))
	}

	expectedFile := "testdata/expected.txt"
	expected, err := os.ReadFile(expectedFile)
	if err != nil {
		t.Error("failed to open expected file", err)
	}

	if string(expected) != buf.String() {
		t.Errorf("out = %q, want %q", buf.String(), expected)
	}

	if 4 != strings.Count(bufErr.String(), "\n") {
		t.Errorf("warnings = %q, want %d", bufErr.String(), 4)
	}

}
