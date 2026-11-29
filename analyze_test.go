// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/bimime

package bimime

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// noProgressReader simulates a broken reader that never returns bytes or an error.
type noProgressReader struct{}

// intermittentReader returns empty reads before serving its input.
type intermittentReader struct {
	// data is the input returned after the empty reads.
	data []byte
	// zeroReads counts empty reads already returned.
	zeroReads int
}

// countingReader tracks bytes and calls while serving predefined input.
type countingReader struct {
	// data is the input returned by Read.
	data []byte
	// offset is the next unread byte.
	offset int
	// calls counts calls to Read.
	calls int
}

// oneByteReader returns no more than one byte per call.
type oneByteReader struct {
	// data is the remaining input.
	data []byte
	// calls counts reads performed by the analyzer.
	calls int
}

// dataEOFReader returns its remaining bytes and io.EOF in one call.
type dataEOFReader struct {
	// data is the remaining input.
	data []byte
}

// partialErrorReader returns its remaining bytes together with a read error.
type partialErrorReader struct {
	// data is the remaining input.
	data []byte
	// err is returned with the final bytes.
	err error
}

// Read serves input and records the amount consumed.
func (reader *countingReader) Read(buffer []byte) (int, error) {
	reader.calls++
	if reader.offset >= len(reader.data) {
		return 0, io.EOF
	}

	n := copy(buffer, reader.data[reader.offset:])
	reader.offset += n

	return n, nil
}

// Read serves at most one byte from the remaining input.
func (reader *oneByteReader) Read(buffer []byte) (int, error) {
	reader.calls++
	if len(reader.data) == 0 {
		return 0, io.EOF
	}

	n := copy(buffer[:min(len(buffer), 1)], reader.data)
	reader.data = reader.data[n:]

	return n, nil
}

// Read returns the remaining bytes and EOF, following the io.Reader contract.
func (reader *dataEOFReader) Read(buffer []byte) (int, error) {
	n := copy(buffer, reader.data)
	reader.data = reader.data[n:]

	return n, io.EOF
}

// Read returns the remaining bytes and the configured error.
func (reader *partialErrorReader) Read(buffer []byte) (int, error) {
	n := copy(buffer, reader.data)
	reader.data = reader.data[n:]

	return n, reader.err
}

// Read reports no progress on every call.
func (noProgressReader) Read([]byte) (int, error) {
	return 0, nil
}

// Read returns two temporary empty reads before serving the configured input.
func (reader *intermittentReader) Read(buffer []byte) (int, error) {
	if reader.zeroReads < 2 {
		reader.zeroReads++

		return 0, nil
	}

	n := copy(buffer, reader.data)
	reader.data = reader.data[n:]

	if len(reader.data) == 0 {
		return n, io.EOF
	}

	return n, nil
}

// TestRequiredPrefixProfiles checks prefix budgets for each classification profile.
func TestRequiredPrefixProfiles(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		profile Profile
		want    int
	}{
		{name: "x.p3d", profile: ProfileFast, want: 0},
		{name: "x.p3d", profile: ProfileNormal, want: 4},
		{name: "x.wrp", profile: ProfileNormal, want: 4},
		{name: "x.rvmat", profile: ProfileNormal, want: 4},
		{name: "x.bisurf", profile: ProfileNormal, want: 4},
		{name: "x.png", profile: ProfileNormal, want: 0},
		{name: "x.sqf", profile: ProfileNormal, want: 0},
		{name: "x.hlsl", profile: ProfileNormal, want: 0},
		{name: "x.glsl", profile: ProfileNormal, want: 0},
		{name: "x.unknown", profile: ProfileNormal, want: 0},
		{name: "x.png", profile: ProfileThorough, want: thoroughPrefixSize},
		{name: "x.cfg", profile: ProfileThorough, want: semanticPrefixSize},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name+"/"+string(rune('0'+testCase.profile)), func(t *testing.T) {
			t.Parallel()

			if got := RequiredPrefix(testCase.name, testCase.profile); got != testCase.want {
				t.Fatalf("RequiredPrefix(%q, %d) = %d, want %d", testCase.name, testCase.profile, got, testCase.want)
			}
		})
	}
}

// TestAnalyzeHonorsProfileAndRelations checks profile-gated probes and evidence relations.
func TestAnalyzeHonorsProfileAndRelations(t *testing.T) {
	t.Parallel()

	png := []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}
	fast := Analyze("script.sqf", png, ProfileFast)

	if fast.Type != "text.sqf" || fast.Relation != RelationPathOnly {
		t.Fatalf("fast result = %+v, want path-only SQF", fast)
	}

	normal := Analyze("script.sqf", png, ProfileNormal)
	if normal.Type != "text.sqf" || normal.ByContent != "" || normal.Relation != RelationPathOnly {
		t.Fatalf("normal result = %+v, want path-only SQF", normal)
	}

	normalOverread := Analyze("model.p3d", png, ProfileNormal)
	if normalOverread.Type != "bi.p3d" || normalOverread.ByContent != "" ||
		normalOverread.Relation != RelationPathOnly {
		t.Fatalf("normal over-read result = %+v, want path-only P3D", normalOverread)
	}

	thorough := Analyze("script.sqf", png, ProfileThorough)
	if thorough.Type != "image.png" || thorough.ByPath != "text.sqf" ||
		thorough.ByContent != "image.png" || thorough.Relation != RelationConflict {
		t.Fatalf("thorough result = %+v, want SQF/PNG conflict", thorough)
	}

	if !thorough.Has(FlagIncomplete) {
		t.Fatal("short thorough prefix must be marked incomplete")
	}

	refined := Analyze("model.p3d", []byte("ODOL"), ProfileNormal)
	if refined.Type != "bi.p3d.odol" || refined.ByPath != "bi.p3d" ||
		refined.ByContent != "bi.p3d.odol" || refined.Relation != RelationRefined {
		t.Fatalf("P3D result = %+v, want ODOL refinement", refined)
	}

	rvmat := Analyze("material.rvmat", []byte{0x00, 'r', 'a', 'P'}, ProfileNormal)
	if rvmat.Type != "bi.rvmat.bin" || rvmat.ByContent != "bi.rap" || rvmat.Relation != RelationRefined {
		t.Fatalf("RVMat result = %+v, want RAP refinement", rvmat)
	}
}

// TestAnalyzePatternRefinement checks content patterns refine generic path types.
func TestAnalyzePatternRefinement(t *testing.T) {
	t.Parallel()

	result := Analyze("vehicle.cfg", []byte("class CfgModels { class Test {}; };"), ProfileThorough)
	if result.Type != "bi.model.cfg" || result.ByPath != "text.cfg" ||
		result.ByContent != "bi.model.cfg" || result.ContentSource != ContentSourcePattern ||
		result.Relation != RelationRefined {
		t.Fatalf("result = %+v, want model config refinement", result)
	}

	if !result.Has(FlagIncomplete) {
		t.Fatal("short pattern sample must be marked incomplete")
	}
}

// TestAnalyzePatternHintPreservesRegexpSemantics checks pattern hints preserve regexp matching rules.
func TestAnalyzePatternHintPreservesRegexpSemantics(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want TypeID
	}{
		{name: "case insensitive", text: "CLASS   CFGMODELS", want: "bi.model.cfg"},
		{name: "word boundary before class", text: "myclass CfgModels", want: "text.cfg"},
		{name: "word boundary after CfgModels", text: "class CfgModelsExtra", want: "text.cfg"},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			result := Analyze("vehicle.cfg", []byte(testCase.text), ProfileThorough)
			if result.Type != testCase.want {
				t.Fatalf("Analyze type = %q, want %q", result.Type, testCase.want)
			}
		})
	}
}

// TestAnalyzeCfgModelsComments checks that only declaration tokens contribute model config evidence.
func TestAnalyzeCfgModelsComments(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want TypeID
	}{
		{name: "line comment", text: "// class CfgModels {}", want: "text.cfg"},
		{name: "block comment", text: "/* class CfgModels {} */", want: "text.cfg"},
		{name: "multiline block", text: "/* first line\nclass CfgModels {} */", want: "text.cfg"},
		{name: "truncated block", text: "/* class CfgModels {", want: "text.cfg"},
		{name: "quoted declaration", text: "value = \"class CfgModels\";", want: "text.cfg"},
		{name: "quoted comment marker", text: "value = \"/*\"; // class CfgModels", want: "text.cfg"},
		{name: "quoted double quote", text: "value = \"\"\"class CfgModels\"\"\";", want: "text.cfg"},
		{name: "after line comment", text: "// class CfgModels {}\r\nclass CfgModels {};", want: "bi.model.cfg"},
		{name: "after CR comment", text: "// prefix\rclass CfgModels {};", want: "bi.model.cfg"},
		{name: "after block comment", text: "/* class CfgModels {} */ class CfgModels {};", want: "bi.model.cfg"},
		{name: "after quoted slash", text: "value = \"//\"; class CfgModels {};", want: "bi.model.cfg"},
		{name: "after quoted block", text: "value = \"/*\"; class CfgModels {};", want: "bi.model.cfg"},
		{name: "block between tokens", text: "cLaSs/* separator */CfGmOdElS {};", want: "bi.model.cfg"},
		{name: "line comment between tokens", text: "class// separator\nCfgModels {};", want: "bi.model.cfg"},
		{name: "split identifier", text: "class Cfg/* separator */Models {};", want: "text.cfg"},
		{name: "longer identifier", text: "myclass/* separator */CfgModels {};", want: "text.cfg"},
		{name: "punctuation between tokens", text: "class/* separator */; CfgModels {};", want: "text.cfg"},
		{name: "name use before declaration", text: "value = CfgModels; class CfgModels {};", want: "bi.model.cfg"},
		{name: "name use before comment", text: "value = CfgModels; // class CfgModels {};", want: "text.cfg"},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			prefix := []byte(testCase.text)
			result := Analyze("vehicle.cfg", prefix, ProfileThorough)

			if result.Type != testCase.want {
				t.Fatalf("Analyze = %+v, want type %q", result, testCase.want)
			}

			if !bytes.Equal(prefix, []byte(testCase.text)) {
				t.Fatal("Analyze modified the input prefix")
			}
		})
	}
}

// TestAnalyzeHonorsRequiredPrefixBudget checks extra caller bytes do not exceed the planned probe budget.
func TestAnalyzeHonorsRequiredPrefixBudget(t *testing.T) {
	t.Parallel()

	name := "vehicle.cfg"
	required := RequiredPrefix(name, ProfileThorough)
	prefix := bytes.Repeat([]byte{' '}, required+500)
	copy(prefix[4500:], "class CfgModels")

	direct := Analyze(name, prefix, ProfileThorough)

	fromReader, err := AnalyzeReader(name, bytes.NewReader(prefix), ProfileThorough)
	if err != nil {
		t.Fatalf("AnalyzeReader: %v", err)
	}

	if direct != fromReader {
		t.Fatalf(
			"Analyze=%+v, AnalyzeReader=%+v; want equal results within the %d-byte budget",
			direct, fromReader, required,
		)
	}

	if direct.Type != "text.cfg" || direct.ByContent != "" || direct.Has(FlagIncomplete) {
		t.Fatalf("Analyze result = %+v, want complete path-only config within the prefix budget", direct)
	}
}

// TestAnalyzeReaderBoundsAndNoProgress checks bounded reads and broken-reader handling.
func TestAnalyzeReaderBoundsAndNoProgress(t *testing.T) {
	t.Parallel()

	reader := &countingReader{data: []byte("ODOL extra bytes")}

	result, err := AnalyzeReader("model.p3d", reader, ProfileNormal)
	if err != nil {
		t.Fatalf("AnalyzeReader: %v", err)
	}

	if reader.offset != 4 || result.Type != "bi.p3d.odol" {
		t.Fatalf("read %d bytes, result %+v; want 4 bytes and ODOL", reader.offset, result)
	}

	unused := &countingReader{data: []byte("ignored")}
	if _, err := AnalyzeReader("script.sqf", unused, ProfileNormal); err != nil {
		t.Fatalf("AnalyzeReader without planned read: %v", err)
	}

	if unused.calls != 0 {
		t.Fatalf("reader calls = %d, want 0", unused.calls)
	}

	if _, err := AnalyzeReader("script.sqf", nil, ProfileNormal); err != nil {
		t.Fatalf("nil reader with zero requirement: %v", err)
	}

	if _, err := AnalyzeReader("x.p3d", noProgressReader{}, ProfileNormal); !errors.Is(err, io.ErrNoProgress) {
		t.Fatalf("no-progress error = %v, want io.ErrNoProgress", err)
	}
}

// TestAnalyzeReaderShortInputAndFileFastPath checks short input and zero-read file classification.
func TestAnalyzeReaderShortInputAndFileFastPath(t *testing.T) {
	t.Parallel()

	result, err := AnalyzeReader("model.p3d", strings.NewReader("OD"), ProfileNormal)
	if err != nil {
		t.Fatalf("short reader: %v", err)
	}

	if result.Type != "bi.p3d" || !result.Has(FlagIncomplete) {
		t.Fatalf("short result = %+v, want incomplete generic P3D", result)
	}

	result, err = AnalyzeFile("missing.png", ProfileNormal)
	if err != nil {
		t.Fatalf("zero-read file fast path: %v", err)
	}

	if result.Type != "image.png" || result.RequiredPrefix != 0 {
		t.Fatalf("file fast-path result = %+v", result)
	}
}

// TestAnalyzeReaderOneByteReads checks prefix reading across repeated one-byte reads.
func TestAnalyzeReaderOneByteReads(t *testing.T) {
	t.Parallel()

	reader := &oneByteReader{data: []byte("ODOL trailing data")}

	result, err := AnalyzeReader("model.p3d", reader, ProfileNormal)
	if err != nil {
		t.Fatalf("AnalyzeReader: %v", err)
	}

	if result.Type != "bi.p3d.odol" || reader.calls != 4 || string(reader.data) != " trailing data" {
		t.Fatalf(
			"result = %+v, calls = %d, remaining = %q; want ODOL after four one-byte reads",
			result, reader.calls, reader.data,
		)
	}
}

// TestAnalyzeReaderEOFBehavior checks EOF and data-with-EOF produce incomplete results.
func TestAnalyzeReaderEOFBehavior(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		reader io.Reader
	}{
		{name: "immediate EOF", reader: strings.NewReader("")},
		{name: "data with EOF", reader: &dataEOFReader{data: []byte("OD")}},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			result, err := AnalyzeReader("model.p3d", testCase.reader, ProfileNormal)
			if err != nil {
				t.Fatalf("AnalyzeReader: %v", err)
			}

			if result.Type != "bi.p3d" || !result.Has(FlagIncomplete) {
				t.Fatalf("result = %+v, want incomplete generic P3D", result)
			}
		})
	}
}

// TestAnalyzeReaderReturnsErrorAfterPartialData checks read errors are returned with partial input.
func TestAnalyzeReaderReturnsErrorAfterPartialData(t *testing.T) {
	t.Parallel()

	readErr := errors.New("partial read failure")
	reader := &partialErrorReader{data: []byte("OD"), err: readErr}
	_, err := AnalyzeReader("model.p3d", reader, ProfileNormal)

	if !errors.Is(err, readErr) {
		t.Fatalf("AnalyzeReader error = %v, want partial read failure", err)
	}
}

// TestAnalyzeReaderFastSkipsRead checks the Fast profile does not consume reader data.
func TestAnalyzeReaderFastSkipsRead(t *testing.T) {
	t.Parallel()

	reader := &countingReader{data: []byte("ODOL")}

	result, err := AnalyzeReader("model.p3d", reader, ProfileFast)
	if err != nil {
		t.Fatalf("AnalyzeReader: %v", err)
	}

	if reader.calls != 0 || result.Type != "bi.p3d" || result.RequiredPrefix != 0 {
		t.Fatalf("reader calls = %d, result = %+v; want no reads and path-only P3D", reader.calls, result)
	}
}

// TestAnalyzeReaderIntermittentNoProgress checks temporary empty reads do not abort prefix reading.
func TestAnalyzeReaderIntermittentNoProgress(t *testing.T) {
	t.Parallel()

	reader := &intermittentReader{data: []byte("ODOL")}

	result, err := AnalyzeReader("model.p3d", reader, ProfileNormal)
	if err != nil {
		t.Fatalf("AnalyzeReader: %v", err)
	}

	if result.Type != "bi.p3d.odol" || reader.zeroReads != 2 {
		t.Fatalf("result = %+v, zero reads = %d; want ODOL and two zero reads", result, reader.zeroReads)
	}
}

// TestAnalyzeReaderExpectedContentMissing checks complete verifier input sets the missing-content flag.
func TestAnalyzeReaderExpectedContentMissing(t *testing.T) {
	t.Parallel()

	result, err := AnalyzeReader(
		"texture.png",
		strings.NewReader(strings.Repeat("x", thoroughPrefixSize)),
		ProfileThorough,
	)
	if err != nil {
		t.Fatalf("AnalyzeReader: %v", err)
	}

	if result.Type != "image.png" || result.Relation != RelationPathOnly ||
		!result.Has(FlagExpectedContentMissing) || result.Has(FlagIncomplete) {
		t.Fatalf("result = %+v, want complete PNG path evidence with missing content", result)
	}
}

// TestAnalyzeExpectedContentMissingUsesVerifierPrefix
// checks the flag waits for each verifier's full prefix.
func TestAnalyzeExpectedContentMissingUsesVerifierPrefix(t *testing.T) {
	t.Parallel()

	prefix := []byte("12345678")
	result := Analyze("x.png", prefix, ProfileThorough)

	if result.RequiredPrefix != thoroughPrefixSize || !result.Has(FlagIncomplete) ||
		!result.Has(FlagExpectedContentMissing) {
		t.Fatalf("8-byte PNG result = %+v, want incomplete and missing expected content", result)
	}

	short := Analyze("x.png", prefix[:len(prefix)-1], ProfileThorough)
	if !short.Has(FlagIncomplete) || short.Has(FlagExpectedContentMissing) {
		t.Fatalf("7-byte PNG result = %+v, want incomplete without a missing-content flag", short)
	}

	withoutVerifier := Analyze("script.sqf", bytes.Repeat([]byte{'x'}, thoroughPrefixSize), ProfileThorough)
	if withoutVerifier.Has(FlagExpectedContentMissing) {
		t.Fatalf("SQF result = %+v, want no missing-content flag without a verifier", withoutVerifier)
	}
}

// TestStructuredVerifierUsesTargetPrefix
// checks missing evidence is reported after the target header is available.
func TestStructuredVerifierUsesTargetPrefix(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		verifySize int
	}{
		{name: "texture.dds", verifySize: 148},
		{name: "texture.edds", verifySize: 148},
		{name: "archive.pak", verifySize: 12},
		{name: "animation.anm", verifySize: 16},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			prefix := bytes.Repeat([]byte{'x'}, testCase.verifySize)
			result := Analyze(testCase.name, prefix, ProfileThorough)

			if result.RequiredPrefix != thoroughPrefixSize || !result.Has(FlagIncomplete) ||
				!result.Has(FlagExpectedContentMissing) {
				t.Fatalf("result with %d bytes = %+v, want target verifier rejection", len(prefix), result)
			}

			shortPrefix := prefix[:len(prefix)-1]
			short := Analyze(testCase.name, shortPrefix, ProfileThorough)

			if !short.Has(FlagIncomplete) || short.Has(FlagExpectedContentMissing) {
				t.Fatalf(
					"result with %d bytes = %+v, want no rejection before target verifier is complete",
					len(shortPrefix), short,
				)
			}
		})
	}
}

// TestOptionalRAPRefinement checks source and binarized variants of ambiguous extensions.
func TestOptionalRAPRefinement(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		source   string
		textID   TypeID
		binaryID TypeID
	}{
		{
			name:     "surface.rvmat",
			source:   "ambient[] = {1,1,1,1};",
			textID:   "bi.rvmat",
			binaryID: "bi.rvmat.bin",
		},
		{
			name:     "terrain.bisurf",
			source:   "rough = 0.1;",
			textID:   "bi.surface.bisurf",
			binaryID: "bi.surface.bisurf.bin",
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			prefix := []byte(testCase.source + strings.Repeat(" ", thoroughPrefixSize-len(testCase.source)))
			for _, size := range []int{4, len(prefix)} {
				result := Analyze(testCase.name, prefix[:size], ProfileThorough)
				if result.Type != testCase.textID ||
					result.ByPath != testCase.textID ||
					result.ByContent != "" ||
					result.Relation != RelationPathOnly ||
					result.Has(FlagExpectedContentMissing) ||
					result.Has(FlagIncomplete) != (size < thoroughPrefixSize) {
					t.Errorf("Analyze with %d bytes = %+v, want source path evidence without RAP", size, result)
				}
			}

			binary := Analyze(testCase.name, []byte("\x00raP"), ProfileNormal)
			if binary.Type != testCase.binaryID ||
				binary.ByPath != testCase.textID ||
				binary.ByContent != "bi.rap" ||
				binary.Relation != RelationRefined ||
				binary.Flags != 0 {
				t.Errorf("Analyze RAP = %+v, want complete refinement to %q", binary, testCase.binaryID)
			}
		})
	}
}

// TestBinPathsRequireRAP checks named RAP binaries still report a missing signature.
func TestBinPathsRequireRAP(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"config.bin", "mod.bin"} {
		name := name
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			prefix := []byte("text")
			short := Analyze(name, prefix[:3], ProfileThorough)
			complete := Analyze(name, prefix, ProfileThorough)

			if short.Has(FlagExpectedContentMissing) ||
				!complete.Has(FlagExpectedContentMissing) ||
				complete.Relation != RelationPathOnly {
				t.Fatalf("results = %+v and %+v, want missing RAP only with 4 bytes", short, complete)
			}
		})
	}
}

// TestOptionalPatternRefinementDoesNotRequireContent
// checks pattern refinement is not treated as required verification.
func TestOptionalPatternRefinementDoesNotRequireContent(t *testing.T) {
	t.Parallel()

	prefix := bytes.Repeat([]byte{'x'}, semanticPrefixSize)

	for _, name := range []string{"foo.cfg", "foo.xml", "model.cfg", "ceproject-config.xml"} {
		name := name
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			result := Analyze(name, prefix, ProfileThorough)
			if result.Has(FlagIncomplete) || result.Has(FlagExpectedContentMissing) {
				t.Fatalf("Analyze(%q) = %+v, want complete path evidence without required content", name, result)
			}
		})
	}
}

// TestAnalyzeReaderAndFileMatchAnalyze
// checks all entry points return identical results for the same input.
func TestAnalyzeReaderAndFileMatchAnalyze(t *testing.T) {
	t.Parallel()

	data := []byte("ODOL")

	readerResult, err := AnalyzeReader("model.p3d", strings.NewReader(string(data)), ProfileNormal)
	if err != nil {
		t.Fatalf("AnalyzeReader: %v", err)
	}

	path := filepath.Join(t.TempDir(), "model.p3d")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write test file: %v", err)
	}

	fileResult, err := AnalyzeFile(path, ProfileNormal)
	if err != nil {
		t.Fatalf("AnalyzeFile: %v", err)
	}

	want := Analyze("model.p3d", data, ProfileNormal)
	if readerResult != want || fileResult != want {
		t.Fatalf("Analyze=%+v, Reader=%+v, File=%+v; want equal results", want, readerResult, fileResult)
	}
}

// TestAnalyzePreservesPathSpacesAndSeparators
// checks path matching handles separators without trimming names.
func TestAnalyzePreservesPathSpacesAndSeparators(t *testing.T) {
	t.Parallel()

	if got := Analyze("dir\\Texture.PNG", nil, ProfileFast).Type; got != "image.png" {
		t.Fatalf("Windows-style path type = %q, want image.png", got)
	}

	if got := Analyze("dir/Texture.PNG", nil, ProfileFast).Type; got != "image.png" {
		t.Fatalf("slash path type = %q, want image.png", got)
	}

	if got := Analyze("Texture.PNG ", nil, ProfileFast).Type; got != UnknownID {
		t.Fatalf("space-suffixed name type = %q, want unknown", got)
	}

	if got := Analyze(" config.cpp", nil, ProfileFast).Type; got != "bi.config.rv.cpp" {
		t.Fatalf("space-prefixed config type = %q, want extension mapping", got)
	}
}

// TestAnalyzeRejectsInvalidProfile checks invalid profiles panic instead of being normalized.
func TestAnalyzeRejectsInvalidProfile(t *testing.T) {
	t.Parallel()

	defer func() {
		if recover() == nil {
			t.Fatal("invalid profile must panic")
		}
	}()

	Analyze("x.png", nil, Profile(255))
}
