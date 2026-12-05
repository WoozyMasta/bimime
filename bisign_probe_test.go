// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/bimime

package bimime

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"
)

// TestSIGProfiles checks path-only profiles and the scoped Thorough read budget.
func TestSIGProfiles(t *testing.T) {
	t.Parallel()

	pathOnly := Result{
		Type:     "bi.audio.sig",
		ByPath:   "bi.audio.sig",
		Relation: RelationPathOnly,
	}
	data := makeBISIGNFixture("DayZ", 128, 3)

	for _, profile := range []Profile{ProfileFast, ProfileNormal} {
		if got := Analyze("x.sig", data, profile); got != pathOnly {
			t.Errorf("Analyze .sig with profile %d = %+v, want %+v", profile, got, pathOnly)
		}
	}

	if got := RequiredPrefix("x.SIG", ProfileThorough); got != 9258 {
		t.Errorf("RequiredPrefix for .SIG = %d, want 9258", got)
	}

	for _, path := range []string{"", "x.bikey", "x.bisign", "x.png"} {
		if got := RequiredPrefix(path, ProfileThorough); got != thoroughPrefixSize {
			t.Errorf("RequiredPrefix(%q) = %d, want %d", path, got, thoroughPrefixSize)
		}
	}
}

// TestSIGBISIGNRecognition covers legacy versions, varying key widths and misleading key names.
func TestSIGBISIGNRecognition(t *testing.T) {
	t.Parallel()

	for _, data := range [][]byte{
		makeBISIGNFixture("", 64, 1),
		makeBISIGNFixture("DayZ", 128, 2),
		makeBISIGNFixture("OggS", 256, 3),
		makeBISIGNFixture(strings.Repeat("x", 1024), 2048, 3),
	} {
		want := Result{
			Type:           "bi.sign.bisign",
			ByPath:         "bi.audio.sig",
			ByContent:      "bi.sign.bisign",
			Relation:       RelationConflict,
			ContentSource:  ContentSourceStructure,
			Flags:          FlagIncomplete,
			RequiredPrefix: 9258,
		}
		if got := Probe("x.SIG", data); got != want {
			t.Errorf("Probe for %d bytes = %+v, want %+v", len(data), got, want)
		}

		reader := bytes.NewReader(data)
		if got, err := AnalyzeReader("x.SIG", reader, ProfileThorough); err != nil || got != want || reader.Len() != 0 {
			t.Errorf("AnalyzeReader for %d bytes = %+v, %v, %d unread", len(data), got, err, reader.Len())
		}
	}
}

// TestSIGFallback checks that only complete BISIGN framing overrides the audio type.
func TestSIGFallback(t *testing.T) {
	t.Parallel()

	const (
		keyHeader = len("DayZ") + 1
		modulus   = keyHeader + 24
		block1    = modulus + 128
		version   = block1 + 4 + 128
		block2    = version + 4
		block3    = block2 + 4 + 128
	)

	valid := makeBISIGNFixture("DayZ", 128, 2)
	oversized := append(makeBISIGNFixture(strings.Repeat("x", 1024), 2048, 3), 0, 0)
	testCases := map[string][]byte{
		"audio":                               []byte("AudioSignalResClass { }"),
		"unrelated magic":                     []byte("OggS\x00\x02"),
		"public key":                          valid[:block1],
		"truncated":                           valid[:len(valid)-1],
		"trailing byte":                       append(bytes.Clone(valid), 0),
		"long key name":                       makeBISIGNFixture(strings.Repeat("x", 1025), 64, 3),
		"max-size signature with extra bytes": oversized,
	}

	for _, field := range []struct {
		name   string
		offset int
		value  uint32
	}{
		{name: "key length field", offset: keyHeader, value: 128},
		{name: "key header", offset: keyHeader + 4, value: 0x0207},
		{name: "extra header", offset: keyHeader + 8, value: 0},
		{name: "RSA tag", offset: keyHeader + 12, value: 0},
		{name: "non-power-of-two key", offset: keyHeader + 16, value: 768},
		{name: "oversized key", offset: keyHeader + 16, value: 32768},
		{name: "RSA exponent", offset: keyHeader + 20, value: 1},
		{name: "first signature length", offset: block1, value: 127},
		{name: "unsupported signature version", offset: version, value: 4},
		{name: "second signature length", offset: block2, value: 0},
		{name: "third signature length", offset: block3, value: ^uint32(0)},
	} {
		data := bytes.Clone(valid)
		binary.LittleEndian.PutUint32(data[field.offset:], field.value)

		testCases[field.name] = data
	}

	badModulus := bytes.Clone(valid)
	badModulus[block1-1] = 0x7F
	testCases["modulus missing high bit"] = badModulus

	for name, data := range testCases {
		want := Result{
			Type:           "bi.audio.sig",
			ByPath:         "bi.audio.sig",
			Relation:       RelationPathOnly,
			RequiredPrefix: 9258,
		}
		if len(data) < want.RequiredPrefix {
			want.Flags = FlagIncomplete
		}

		if got := Probe("x.sig", data); got != want {
			t.Errorf("Probe for %s = %+v, want %+v", name, got, want)
		}
	}

	reader := bytes.NewReader(oversized)
	got, err := AnalyzeReader("x.sig", reader, ProfileThorough)

	if err != nil || got.Type != "bi.audio.sig" || reader.Len() != 1 {
		t.Errorf("AnalyzeReader with trailing bytes = %+v, %v, %d unread", got, err, reader.Len())
	}
}

// makeBISIGNFixture builds a framed signature with synthetic modulus and block contents.
func makeBISIGNFixture(name string, keyBytes, version uint32) []byte {
	data := append([]byte(name), 0)
	data = binary.LittleEndian.AppendUint32(data, 20+keyBytes)
	data = append(data, "\x06\x02\x00\x00\x00\x24\x00\x00RSA1"...)
	data = binary.LittleEndian.AppendUint32(data, 8*keyBytes)
	data = binary.LittleEndian.AppendUint32(data, 65537)
	data = append(data, make([]byte, keyBytes)...)
	data[len(data)-1] = 0x80

	for block := 1; block <= 3; block++ {
		data = binary.LittleEndian.AppendUint32(data, keyBytes)
		data = append(data, make([]byte, keyBytes)...)

		if block == 1 {
			data = binary.LittleEndian.AppendUint32(data, version)
		}
	}

	return data
}
