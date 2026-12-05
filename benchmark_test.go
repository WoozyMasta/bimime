// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/bimime

package bimime

import (
	"bytes"
	"strconv"
	"testing"
)

var (
	// benchmarkSamples provides a mixed 100k-entry workload.
	benchmarkSamples = buildBenchmarkSamples(100_000)
	// benchmarkResultSink keeps benchmark results observable.
	benchmarkResultSink Result
	// benchmarkCountSink keeps aggregate benchmark values observable.
	benchmarkCountSink int
)

// benchmarkSample stores a logical name and a reusable content prefix.
type benchmarkSample struct {
	name   string // name is the path supplied to the classifier.
	prefix []byte // prefix is caller-owned content available to the classifier.
}

// BenchmarkAnalyze100K measures classification throughput on a mixed 100k-entry workload.
func BenchmarkAnalyze100K(b *testing.B) {
	profiles := []struct {
		name    string
		profile Profile
	}{
		{name: "Fast", profile: ProfileFast},
		{name: "Normal", profile: ProfileNormal},
		{name: "Thorough", profile: ProfileThorough},
	}

	for _, testCase := range profiles {
		testCase := testCase
		b.Run(testCase.name, func(b *testing.B) {
			b.ResetTimer()

			for iteration := 0; iteration < b.N; iteration++ {
				for _, sample := range benchmarkSamples {
					benchmarkResultSink = Analyze(sample.name, sample.prefix, testCase.profile)
				}
			}
		})
	}
}

// BenchmarkRequiredPrefix measures profile-specific prefix planning costs.
func BenchmarkRequiredPrefix(b *testing.B) {
	testCases := []struct {
		label   string
		name    string
		profile Profile
	}{
		{label: "Fast", name: "texture.png", profile: ProfileFast},
		{label: "NormalPathOnly", name: "script.sqf", profile: ProfileNormal},
		{label: "NormalAmbiguous", name: "model.p3d", profile: ProfileNormal},
		{label: "Thorough", name: "texture.png", profile: ProfileThorough},
	}

	for _, testCase := range testCases {
		testCase := testCase
		b.Run(testCase.label, func(b *testing.B) {
			b.ReportAllocs()

			for iteration := 0; iteration < b.N; iteration++ {
				benchmarkCountSink = RequiredPrefix(testCase.name, testCase.profile)
			}
		})
	}
}

// BenchmarkAnalyze measures in-memory classification across representative profiles and inputs.
func BenchmarkAnalyze(b *testing.B) {
	patternPrefix := make([]byte, semanticPrefixSize)
	copy(patternPrefix, "class CfgModels { class Test {}; };")

	commentedPatternPrefix := make([]byte, semanticPrefixSize)
	copy(commentedPatternPrefix, "/* class CfgModels {}; */\nclass/* separator */CfgModels { class Test {}; };")

	thoroughPrefix := make([]byte, thoroughPrefixSize)
	copy(thoroughPrefix, []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A})

	pboPrefix := make([]byte, thoroughPrefixSize)
	copy(pboPrefix, "\x00sreV")

	rvmatPrefix := make([]byte, thoroughPrefixSize)
	copy(rvmatPrefix, "ambient[] = {1,1,1,1};")

	eddsPrefix := makeDDSFixture("DX10", 156)
	copy(eddsPrefix[148:], "COPY\x08\x00\x00\x00")

	ktx2Prefix := make([]byte, thoroughPrefixSize)
	copy(ktx2Prefix, "\xABKTX 20\xBB\r\n\x1A\n")

	blendPrefix := make([]byte, thoroughPrefixSize)
	copy(blendPrefix, "BLENDER17-01v0500")

	fbxPrefix := make([]byte, thoroughPrefixSize)
	copy(fbxPrefix, "Kaydara FBX Binary  \x00\x1A\x00")

	navTilePrefix := make([]byte, thoroughPrefixSize)
	copy(navTilePrefix, "FORM\x00\x00\x54\x74NAVDTIHE")

	testCases := []struct {
		label   string
		name    string
		prefix  []byte
		profile Profile
	}{
		{
			label:   "Fast",
			name:    "texture.png",
			profile: ProfileFast,
		},
		{
			label:   "FastEBO",
			name:    "archive.ebo",
			profile: ProfileFast,
		},
		{
			label:   "NormalPathOnly",
			name:    "script.sqf",
			profile: ProfileNormal,
		},
		{
			label:   "NormalHLSL",
			name:    "model.hlsl",
			profile: ProfileNormal,
		},
		{
			label:   "FastGLSL",
			name:    "model.glsl",
			profile: ProfileFast,
		},
		{
			label:   "NormalRefine4B",
			name:    "model.p3d",
			prefix:  []byte("ODOL"),
			profile: ProfileNormal,
		},
		{
			label:   "ThoroughBinary",
			name:    "texture.png",
			prefix:  thoroughPrefix,
			profile: ProfileThorough,
		},
		{
			label:   "ThoroughPBO",
			name:    "archive.pbo",
			prefix:  pboPrefix,
			profile: ProfileThorough,
		},
		{
			label:   "ThoroughEBO",
			name:    "archive.ebo",
			prefix:  pboPrefix,
			profile: ProfileThorough,
		},
		{
			label:   "ThoroughRVMatText",
			name:    "material.rvmat",
			prefix:  rvmatPrefix,
			profile: ProfileThorough,
		},
		{
			label:   "ThoroughEDDSDX10",
			name:    "texture.edds",
			prefix:  eddsPrefix,
			profile: ProfileThorough,
		},
		{
			label:   "ThoroughKTX2",
			name:    "texture.ktx2",
			prefix:  ktx2Prefix,
			profile: ProfileThorough,
		},
		{
			label:   "ThoroughBlend",
			name:    "scene.blend",
			prefix:  blendPrefix,
			profile: ProfileThorough,
		},
		{
			label:   "ThoroughFBX",
			name:    "scene.fbx",
			prefix:  fbxPrefix,
			profile: ProfileThorough,
		},
		{
			label:   "ThoroughNavTile",
			name:    "worlds/nav.ntile",
			prefix:  navTilePrefix,
			profile: ProfileThorough,
		},
		{
			label:   "ThoroughAudioSIG",
			name:    "audio/door.sig",
			prefix:  []byte("AudioSignalResClass { }"),
			profile: ProfileThorough,
		},
		{
			label:   "ThoroughBinarySIG",
			name:    "addons/archive.sig",
			prefix:  makeBISIGNFixture("DayZ", 128, 3),
			profile: ProfileThorough,
		},
		{
			label:   "ThoroughPattern4K",
			name:    "vehicle.cfg",
			prefix:  patternPrefix,
			profile: ProfileThorough,
		},
		{
			label:   "ThoroughPatternComment4K",
			name:    "vehicle.cfg",
			prefix:  commentedPatternPrefix,
			profile: ProfileThorough,
		},
		{
			label:   "ThoroughPatternMiss4K",
			name:    "vehicle.cfg",
			prefix:  bytes.Repeat([]byte{'x'}, semanticPrefixSize),
			profile: ProfileThorough,
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		b.Run(testCase.label, func(b *testing.B) {
			b.ReportAllocs()

			for iteration := 0; iteration < b.N; iteration++ {
				benchmarkResultSink = Analyze(testCase.name, testCase.prefix, testCase.profile)
			}
		})
	}
}

// BenchmarkReadPrefix measures bounded prefix reads at representative sizes.
func BenchmarkReadPrefix(b *testing.B) {
	data := bytes.Repeat([]byte{'x'}, semanticPrefixSize)
	reader := bytes.NewReader(data)

	for _, size := range []int{0, 4, 16, 156, 4096} {
		b.Run(strconv.Itoa(size)+"B", func(b *testing.B) {
			b.ReportAllocs()

			for iteration := 0; iteration < b.N; iteration++ {
				reader.Reset(data)

				prefix, err := readPrefix(reader, size)
				if err != nil {
					b.Fatal(err)
				}

				benchmarkCountSink = len(prefix)
			}
		})
	}
}

// BenchmarkAnalyzeReader measures classification through the reader API.
func BenchmarkAnalyzeReader(b *testing.B) {
	testCases := []struct {
		label   string
		name    string
		profile Profile
		data    []byte
	}{
		{
			label:   "4B",
			name:    "model.p3d",
			profile: ProfileNormal,
			data:    []byte("ODOL"),
		},
		{
			label:   "156B",
			name:    "texture.png",
			profile: ProfileThorough,
			data:    bytes.Repeat([]byte{'x'}, thoroughPrefixSize),
		},
		{
			label:   "4096B",
			name:    "vehicle.cfg",
			profile: ProfileThorough,
			data:    bytes.Repeat([]byte{'x'}, semanticPrefixSize),
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		reader := bytes.NewReader(testCase.data)
		b.Run(testCase.label, func(b *testing.B) {
			b.ReportAllocs()

			for iteration := 0; iteration < b.N; iteration++ {
				reader.Reset(testCase.data)

				result, err := AnalyzeReader(testCase.name, reader, testCase.profile)
				if err != nil {
					b.Fatal(err)
				}

				benchmarkResultSink = result
			}
		})
	}
}

// buildBenchmarkSamples creates a deterministic mixed path/content workload.
func buildBenchmarkSamples(count int) []benchmarkSample {
	bases := []benchmarkSample{
		{name: "texture.png", prefix: []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}},
		{name: "script.sqf", prefix: []byte("hint \"hello\";")},
		{name: "sound.ogg", prefix: []byte("OggS\x00\x02")},
		{name: "image.jpg", prefix: []byte{0xFF, 0xD8, 0xFF}},
		{name: "model.p3d", prefix: []byte("ODOL")},
		{name: "unknown.xyz", prefix: []byte{0x01, 0x02, 0x03, 0x04}},
	}
	samples := make([]benchmarkSample, count)

	for index := range samples {
		baseIndex := index % 10
		if baseIndex < 8 {
			baseIndex %= 4
		} else {
			baseIndex -= 4
		}

		base := bases[baseIndex]
		samples[index] = benchmarkSample{
			name:   "set/" + strconv.Itoa(index/100) + "/f" + strconv.Itoa(index) + "/" + base.name,
			prefix: base.prefix,
		}
	}

	return samples
}
