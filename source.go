package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	runnel "github.com/runnelhq/sdk-go"

	"github.com/runnelhq/plugin-einvoice/internal/xmlsafe"
)

// source is the input every action shares: the XML of the invoice from a file or as text.
type source struct {
	Path    string `json:"path" doc:"File with the XML of the invoice, relative to the project folder; give either path or xml" schema:"example=invoices/in/rechnung.xml"`
	XML     string `json:"xml" doc:"The XML of the invoice as text, e.g. from a previous step; give either path or xml" schema:"format=runnel-text"`
	MaxSize int64  `json:"maxSize" doc:"Largest document in bytes; at most 104857600 (100 MiB)" schema:"default=10485760"`
}

// sourceLimits describes the limits for the reference of the actions.
var sourceLimits = []string{
	"maxSize limits the document to 10 MiB by default and to at most 100 MiB.",
	"Elements are nested at most 64 levels, a document has at most 1000000 elements.",
}

// sourceErrors describes when reading the input fails, for the reference of the actions.
const sourceErrors = "Fails when neither or both of path and xml are given, when the file cannot be read, when the document " +
	"is larger than maxSize, is a PDF (take the XML out first, e.g. with pdf.attachments), is not UTF-8, " +
	"is not well-formed XML, has a document type declaration (<!DOCTYPE>) or exceeds the limits."

// load reads and checks the document. It returns the limits that apply to it.
func (s source) load(call *runnel.Call) ([]byte, xmlsafe.Limits, error) {
	lim := xmlsafe.DefaultLimits
	if s.MaxSize != 0 {
		if s.MaxSize < 0 || s.MaxSize > xmlsafe.MaxMaxSize {
			return nil, lim, fmt.Errorf("maxSize must be between 1 and %d (%s)", int64(xmlsafe.MaxMaxSize), xmlsafe.Size(xmlsafe.MaxMaxSize))
		}
		lim.MaxSize = s.MaxSize
		lim.MaxText = int(s.MaxSize)
	}
	var data []byte
	switch {
	case s.Path != "" && s.XML != "":
		return nil, lim, errors.New("give either path or xml, not both")
	case s.Path != "":
		var err error
		if data, err = readFile(projectPath(call, s.Path), lim.MaxSize); err != nil {
			return nil, lim, err
		}
	case s.XML != "":
		data = []byte(s.XML)
	default:
		return nil, lim, errors.New("give path or xml")
	}
	data, err := xmlsafe.Prepare(data, lim)
	return data, lim, err
}

// projectPath resolves a path relative to the project folder (ADR 0020 of Runnel).
func projectPath(call *runnel.Call, path string) string {
	if filepath.IsAbs(path) || call == nil || call.ProjectDir == "" {
		return path
	}
	return filepath.Join(call.ProjectDir, path)
}

func readFile(path string, limit int64) ([]byte, error) {
	f, err := os.Open(path) //nolint:gosec // the workflow names the file, like file.read of Runnel
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("the file %s does not exist", path)
		}
		return nil, fmt.Errorf("the file %s cannot be read: %w", path, errors.Unwrap(err))
	}
	defer f.Close() //nolint:errcheck // only read
	if st, err := f.Stat(); err == nil && st.IsDir() {
		return nil, fmt.Errorf("%s is a folder, not a file", path)
	}
	data, err := xmlsafe.ReadAll(f, limit)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return data, nil
}
