package main

import (
	"archive/zip"
	"bytes"
	"io"
	"net/http"
	"os"
	"testing"
)

type archiveTransport []byte

func (data archiveTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(bytes.NewReader(data)),
	}, nil
}

func TestMissingOutputDirectories(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("README.md", []byte("Home"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("law.tmpl", []byte("# {{ .LawName }}"), 0644); err != nil {
		t.Fatal(err)
	}

	var archive bytes.Buffer
	w := zip.NewWriter(&archive)
	f, err := w.Create("ChLaw.json")
	if err != nil {
		t.Fatal(err)
	}
	const source = `{"Laws":[{"LawName":"測試法"}]}`
	if _, err := io.WriteString(f, source); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	original := http.DefaultTransport
	http.DefaultTransport = archiveTransport(archive.Bytes())
	t.Cleanup(func() { http.DefaultTransport = original })

	main()

	for path, want := range map[string]string{
		"raw/ChLaw.json": source,
		"docs/index.md":  "Home",
		"docs/測試法.md":    "# 測試法",
	} {
		got, err := os.ReadFile(path)
		if err != nil {
			t.Error(err)
		} else if string(got) != want {
			t.Errorf("%s: got %q, want %q", path, got, want)
		}
	}
	if _, err := os.Stat("depot/測試法.json"); err != nil {
		t.Error(err)
	}
}
