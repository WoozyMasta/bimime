// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/bimime

package bimime

import (
	"errors"
	"testing"
)

// TestProbeContentDetectors checks registered static and structured content signatures.
func TestProbeContentDetectors(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		data []byte
		want TypeID
	}{
		{name: "rap", data: []byte{0, 'r', 'a', 'P'}, want: "bi.rap"},
		{name: "png", data: []byte{0x89, 'P', 'N', 'G', 13, 10, 26, 10}, want: "image.png"},
		{name: "jpeg", data: []byte{0xFF, 0xD8, 0xFF}, want: "image.jpeg"},
		{name: "gif", data: []byte("GIF89a"), want: "image.gif"},
		{name: "webp", data: []byte("RIFF\x24\x00\x00\x00WEBP"), want: "image.webp"},
		{name: "ogg", data: []byte("OggS\x00\x02"), want: "audio.ogg"},
		{name: "mp3-id3", data: []byte("ID3\x04\x00\x00"), want: "audio.mp3"},
		{name: "wav", data: []byte("RIFF\x24\x00\x00\x00WAVE"), want: "audio.wav"},
		{name: "mp4", data: []byte{0, 0, 0, 24, 'f', 't', 'y', 'p', 'i', 's', 'o', 'm'}, want: "video.mp4"},
		{name: "pak-form", data: []byte("FORM\x01\x3c\x74\x09PAC1HEAD"), want: "bi.package.pak"},
		{name: "rdb-form", data: []byte("FORM\x00\x01\x2d\x3dRDBC\x06\x00\x00\x00"), want: "bi.db.rdb"},
		{name: "smd-form", data: []byte("FORM\x00\x00\x02\x14SMDFVERS"), want: "bi.world.smd"},
		{name: "odol", data: []byte("ODOL"), want: "bi.p3d.odol"},
		{name: "mlod", data: []byte("MLOD"), want: "bi.p3d.mlod"},
		{name: "oprw", data: []byte("OPRW"), want: "bi.wrp.oprw"},
		{name: "8wvr", data: []byte("8WVR"), want: "bi.wrp.8wvr"},
		{name: "9vbw", data: []byte("9VBW"), want: "bi.wrp.9vbw"},
		{name: "0wzd", data: []byte("0WZD"), want: "bi.wrp.0wzd"},
		{name: "sequence", data: []byte{0xD3, 'S', 'E', 'Q'}, want: "bi.sequence.seq"},
		{name: "shader", data: []byte("DXBC\x00\x00"), want: "bi.shader.dxbc"},
		{name: "GLB 1", data: []byte{'g', 'l', 'T', 'F', 1, 0, 0, 0}, want: "model.glb"},
		{name: "GLB 2", data: []byte{'g', 'l', 'T', 'F', 2, 0, 0, 0}, want: "model.glb"},
		{name: "FBX signature", data: []byte("Kaydara FBX Binary  \x00\x1A"), want: "model.fbx"},
		{name: "FBX little-endian", data: []byte("Kaydara FBX Binary  \x00\x1A\x00"), want: "model.fbx"},
		{name: "FBX big-endian", data: []byte("Kaydara FBX Binary  \x00\x1A\x01"), want: "model.fbx"},
		{name: "Blend 64-bit little-endian", data: []byte("BLENDER-v405"), want: "model.blend"},
		{name: "Blend 64-bit big-endian", data: []byte("BLENDER-V279"), want: "model.blend"},
		{name: "Blend 32-bit little-endian", data: []byte("BLENDER_v279"), want: "model.blend"},
		{name: "Blend 32-bit big-endian", data: []byte("BLENDER_V279"), want: "model.blend"},
		{name: "Blend extended header", data: []byte("BLENDER17-01v0500"), want: "model.blend"},
		{name: "MDMP", data: []byte{'M', 'D', 'M', 'P', 0x93, 0xA7, 0x15, 0xAB}, want: "application.mdmp"},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			result := Probe("", testCase.data)
			if result.Type != testCase.want {
				t.Fatalf("Probe type = %q, want %q; result=%+v", result.Type, testCase.want, result)
			}

			if result.ByContent != testCase.want {
				t.Fatalf("Probe content evidence = %q, want %q", result.ByContent, testCase.want)
			}
		})
	}
}

// TestSceneAndDumpSignatureLookalikes checks incomplete magic and unsupported header markers.
func TestSceneAndDumpSignatureLookalikes(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		data string
	}{
		{name: "GLB text", data: "glTF scene"},
		{name: "GLB truncated version", data: "glTF\x02\x00\x00"},
		{name: "GLB unsupported version", data: "glTF\x03\x00\x00\x00"},
		{name: "FBX text", data: "Kaydara FBX Binary"},
		{name: "FBX truncated header", data: "Kaydara FBX Binary  \x00"},
		{name: "FBX corrupted header", data: "Kaydara FBX Binary  \x00\x1B"},
		{name: "Blender text", data: "BLENDER scene"},
		{name: "Blender truncated architecture", data: "BLENDER-"},
		{name: "Blender unsupported byte order", data: "BLENDER-x405"},
		{name: "Blender unsupported header layout", data: "BLENDER17-02v0500"},
		{name: "MDMP text", data: "MDMP report"},
		{name: "MDMP truncated version", data: "MDMP\x93"},
		{name: "MDMP wrong version", data: "MDMP\x92\xA7"},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := Probe("", []byte(testCase.data)); got.Type != UnknownID || got.ByContent != "" {
				t.Errorf("Probe = %+v, want no content match", got)
			}
		})
	}
}

// TestOptionalSceneMagicPathEvidence checks path evidence for alternate encodings.
func TestOptionalSceneMagicPathEvidence(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		path   string
		prefix string
		typeID TypeID
	}{
		{path: "scene.blend", prefix: "\x1F\x8B\x08", typeID: "model.blend"},
		{path: "scene.blend", prefix: "\x28\xB5\x2F\xFD", typeID: "model.blend"},
		{path: "scene.fbx", prefix: "; FBX 7.4.0 project file\nFBXHeaderExtension: {}", typeID: "model.fbx"},
	}

	for _, testCase := range testCases {
		prefix := make([]byte, thoroughPrefixSize)
		copy(prefix, testCase.prefix)

		want := Result{
			Type:           testCase.typeID,
			ByPath:         testCase.typeID,
			Relation:       RelationPathOnly,
			RequiredPrefix: thoroughPrefixSize,
		}
		if got := Probe(testCase.path, prefix); got != want {
			t.Errorf("Probe(%q, %q) = %+v, want %+v", testCase.path, testCase.prefix, got, want)
		}
	}
}

// TestEnfusionFORMContent checks the form type and first chunk for navmesh tiles and world data.
func TestEnfusionFORMContent(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		path   string
		header string
		typeID TypeID
	}{
		{path: "nav.ntile", header: "FORM\x00\x00\x54\x74NAVDTIHE", typeID: "bi.navmesh.ntile"},
		{path: "world.wst", header: "FORM\x00\x00\x02\xD3WSTRVERS", typeID: "bi.world.wst"},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.path, func(t *testing.T) {
			t.Parallel()

			prefix := []byte(testCase.header)
			contentOnly := Result{
				Type:           testCase.typeID,
				ByContent:      testCase.typeID,
				Relation:       RelationContentOnly,
				ContentSource:  ContentSourceStructure,
				Flags:          FlagIncomplete,
				RequiredPrefix: thoroughPrefixSize,
			}

			if got := Probe("", prefix); got != contentOnly {
				t.Errorf("Probe without a name = %+v, want %+v", got, contentOnly)
			}

			confirmed := contentOnly
			confirmed.ByPath = testCase.typeID
			confirmed.Relation = RelationConfirmed

			if got := Probe(testCase.path, prefix); got != confirmed {
				t.Errorf("Probe with matching extension = %+v, want %+v", got, confirmed)
			}

			prefix[15] = 'X'
			short := Probe(testCase.path, prefix[:15])
			full := Probe(testCase.path, prefix)

			if short.ByContent != "" ||
				short.Has(FlagExpectedContentMissing) ||
				full.ByContent != "" ||
				!full.Has(FlagExpectedContentMissing) {
				t.Errorf("Probe at 15 and 16 bytes = %+v and %+v, want rejection only at 16", short, full)
			}
		})
	}
}

// TestKTXContentEvidence checks independent KTX identifiers and the verification boundary.
func TestKTXContentEvidence(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		path        string
		otherPath   string
		typeID      TypeID
		otherTypeID TypeID
		signature   []byte
	}{
		{
			path:        "texture.ktx",
			otherPath:   "texture.ktx2",
			typeID:      "image.ktx",
			otherTypeID: "image.ktx2",
			signature:   []byte{0xAB, 'K', 'T', 'X', ' ', '1', '1', 0xBB, '\r', '\n', 0x1A, '\n'},
		},
		{
			path:        "texture.ktx2",
			otherPath:   "texture.ktx",
			typeID:      "image.ktx2",
			otherTypeID: "image.ktx",
			signature:   []byte{0xAB, 'K', 'T', 'X', ' ', '2', '0', 0xBB, '\r', '\n', 0x1A, '\n'},
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.path, func(t *testing.T) {
			t.Parallel()

			contentOnly := Result{
				Type:           testCase.typeID,
				ByContent:      testCase.typeID,
				Relation:       RelationContentOnly,
				ContentSource:  ContentSourceMagic,
				Flags:          FlagIncomplete,
				RequiredPrefix: thoroughPrefixSize,
			}
			if got := Probe("", testCase.signature); got != contentOnly {
				t.Errorf("Probe without name = %+v, want %+v", got, contentOnly)
			}

			confirmed := contentOnly
			confirmed.ByPath = testCase.typeID
			confirmed.Relation = RelationConfirmed

			if got := Probe(testCase.path, testCase.signature); got != confirmed {
				t.Errorf("Probe matching extension = %+v, want %+v", got, confirmed)
			}

			conflict := contentOnly
			conflict.ByPath = testCase.otherTypeID
			conflict.Relation = RelationConflict

			if got := Probe(testCase.otherPath, testCase.signature); got != conflict {
				t.Errorf("Probe other KTX extension = %+v, want %+v", got, conflict)
			}

			damaged := append([]byte(nil), testCase.signature...)
			damaged[11] = 0
			short := Probe(testCase.path, damaged[:11])
			full := Probe(testCase.path, damaged)

			if short.ByContent != "" ||
				short.Has(FlagExpectedContentMissing) ||
				full.ByContent != "" ||
				!full.Has(FlagExpectedContentMissing) {
				t.Errorf("Probe results = %+v and %+v, want rejection only at 12 bytes", short, full)
			}
		})
	}
}

// TestDDSFamilyFraming checks DDS headers and both kinds of positive EDDS evidence.
func TestDDSFamilyFraming(t *testing.T) {
	t.Parallel()

	dds := makeDDSFixture("DXT1", 136)
	legacy := append([]byte(nil), dds...)
	copy(legacy[128:], "COPY\x08\x00\x00\x00")

	dx10 := makeDDSFixture("DX10", 156)
	legacyDX10 := append([]byte(nil), dx10...)
	copy(legacyDX10[148:], "LZ4 \x08\x00\x00\x00")

	modern := makeDDSFixture("DXT1", 128)
	copy(modern[36:40], "ENF1")

	modernDX10 := makeDDSFixture("DX10", 148)
	copy(modernDX10[36:40], "ENF1")

	badHeaderSize := append([]byte(nil), modern...)
	badHeaderSize[4] = 123

	badPixelSize := append([]byte(nil), legacy...)
	badPixelSize[76] = 31

	negativeBlockSize := append([]byte(nil), legacy...)
	negativeBlockSize[135] = 0x80

	ignoredFourCC := append([]byte(nil), legacy...)
	ignoredFourCC[80] = 0x40 // DDPF_RGB; dwFourCC is unused.
	copy(ignoredFourCC[84:88], "DX10")

	testCases := []struct {
		name   string
		prefix []byte
		want   TypeID
	}{
		{name: "magic only", prefix: dds[:4]},
		{name: "truncated basic header", prefix: dds[:127]},
		{name: "truncated DX10 header", prefix: dx10[:147]},
		{name: "truncated ENF1 header", prefix: modern[:40]},
		{name: "truncated DX10 ENF1 header", prefix: modernDX10[:147]},
		{name: "invalid DDS header size with ENF1", prefix: badHeaderSize},
		{name: "invalid pixel format size with COPY", prefix: badPixelSize},
		{name: "DDS header", prefix: dds[:128], want: "image.dds"},
		{name: "DX10 DDS header", prefix: dx10[:148], want: "image.dds"},
		{name: "DX10 DDS full probe", prefix: dx10, want: "image.dds"},
		{name: "ENF1 header", prefix: modern, want: "image.edds"},
		{name: "DX10 ENF1 header", prefix: modernDX10, want: "image.edds"},
		{name: "COPY descriptor", prefix: legacy, want: "image.edds"},
		{name: "DX10 LZ4 descriptor", prefix: legacyDX10, want: "image.edds"},
		{name: "truncated COPY descriptor", prefix: legacy[:135], want: "image.dds"},
		{name: "truncated DX10 LZ4 descriptor", prefix: legacyDX10[:155], want: "image.dds"},
		{name: "negative block size", prefix: negativeBlockSize, want: "image.dds"},
		{name: "DX10 without FourCC flag uses base offset", prefix: ignoredFourCC, want: "image.edds"},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			result := Probe("", testCase.prefix)
			if result.ByContent != testCase.want ||
				result.Has(FlagIncomplete) != (len(testCase.prefix) < 156) {
				t.Fatalf(
					"Probe = %+v, want content %q for %d bytes",
					result, testCase.want, len(testCase.prefix),
				)
			}

			if testCase.want != "" &&
				(result.Type != testCase.want || result.ContentSource != ContentSourceStructure) {
				t.Fatalf(
					"Probe = %+v, want structured evidence for %q",
					result, testCase.want,
				)
			}
		})
	}
}

// TestPBOContentFraming checks discovery, verification, and the fixed PBO header boundary.
func TestPBOContentFraming(t *testing.T) {
	t.Parallel()

	const (
		pboType = TypeID("bi.pbo")
		header  = "\x00sreV" +
			"\x00\x00\x00\x00\x00\x00\x00\x00" +
			"\x00\x00\x00\x00\x00\x00\x00\x00"
	)

	testCases := []struct {
		name        string
		prefix      string
		wantContent bool
		wantMissing bool
	}{
		{name: "complete header", prefix: header, wantContent: true},
		{name: "header with properties", prefix: header + "prefix\x00test\x00\x00", wantContent: true},
		{name: "truncated header", prefix: header[:20]},
		{name: "marker at zero", prefix: header[1:] + "\x00", wantMissing: true},
		{name: "wrong byte order", prefix: "\x00Vers" + header[5:], wantMissing: true},
		{name: "shifted header", prefix: "\x00" + header, wantMissing: true},
		{name: "nonzero first field", prefix: header[:5] + "\x01" + header[6:], wantMissing: true},
		{name: "nonzero last field", prefix: header[:20] + "\x01", wantMissing: true},
		{name: "no properties header", prefix: "file.txt" + header[5:] + header[5:], wantMissing: true},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			prefix := []byte(testCase.prefix)
			global := Probe("archive.unknown", prefix)
			named := Probe("archive.pbo", prefix)

			if named.ByPath != pboType ||
				named.Type != pboType ||
				!named.Has(FlagIncomplete) ||
				named.Has(FlagExpectedContentMissing) != testCase.wantMissing {
				t.Fatalf("named Probe = %+v, want PBO path and missing content = %t", named, testCase.wantMissing)
			}

			if testCase.wantContent {
				if global.Type != pboType || global.ByContent != pboType || global.ContentSource != ContentSourceMagic {
					t.Errorf("global Probe = %+v, want PBO magic discovery", global)
				}

				if named.ByContent != pboType || named.Relation != RelationConfirmed {
					t.Errorf("named Probe = %+v, want PBO confirmation", named)
				}

				return
			}

			if global.Type != UnknownID || global.ByContent != "" {
				t.Errorf("global Probe = %+v, want no discovery", global)
			}

			if named.ByContent != "" || named.Relation != RelationPathOnly {
				t.Errorf("named Probe = %+v, want only path evidence", named)
			}
		})
	}
}

// TestProbeRejectsInvalidMP3Frame checks invalid MPEG frame headers produce no content evidence.
func TestProbeRejectsInvalidMP3Frame(t *testing.T) {
	t.Parallel()

	for _, prefix := range [][]byte{
		{0xFF, 0xE0, 0x00, 0x00},
		{0xFF, 0xF9, 0x90, 0x64},
		{0xFF, 0xFB, 0xF0, 0x64},
		{0xFF, 0xFB, 0x9C, 0x64},
	} {
		result := Analyze("track.mp3", prefix, ProfileThorough)
		if result.ByContent != "" || result.Relation != RelationPathOnly {
			t.Errorf("Analyze(track.mp3, % x) = %+v, want no MP3 content evidence", prefix, result)
		}
	}
}

// TestWeakSignaturesRequirePathContext
// checks weak signatures verify matching paths without global discovery.
func TestWeakSignaturesRequirePathContext(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		path       string
		prefix     []byte
		want       TypeID
		wantSource ContentSource
	}{
		{name: "PAA", path: "texture.paa", prefix: []byte{1, 255}, want: "image.paa", wantSource: ContentSourceMagic},
		{name: "BMP", path: "image.bmp", prefix: []byte("BM"), want: "image.bmp", wantSource: ContentSourceMagic},
		{
			name:       "MP3 frame",
			path:       "track.mp3",
			prefix:     []byte{0xFF, 0xFB, 0x90, 0x64},
			want:       "audio.mp3",
			wantSource: ContentSourceStructure,
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			global := Probe("unknown.xyz", testCase.prefix)
			if global.Type != UnknownID || global.ByContent != "" {
				t.Fatalf("global Probe result = %+v, want no discovery from weak signature", global)
			}

			verified := Analyze(testCase.path, testCase.prefix, ProfileThorough)
			if verified.Type != testCase.want || verified.ByContent != testCase.want ||
				verified.ContentSource != testCase.wantSource || verified.Relation != RelationConfirmed {
				t.Fatalf("path verification = %+v, want confirmation of %q", verified, testCase.want)
			}
		})
	}

	id3 := Probe("unknown.xyz", []byte("ID3\x04\x00\x00"))
	if id3.Type != "audio.mp3" || id3.ByContent != "audio.mp3" {
		t.Fatalf("ID3 discovery = %+v, want globally discovered MP3", id3)
	}
}

// TestAnalyzePathMappings checks exact names, extensions, and path separators map to registered types.
func TestAnalyzePathMappings(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		want TypeID
	}{
		{name: "x.rvmat", want: "bi.rvmat"},
		{name: "x.bisurf", want: "bi.surface.bisurf"},
		{name: "archive.ebo", want: "bi.ebo"},
		{name: "addons\\archive.EBO", want: "bi.ebo"},
		{name: "x.jpg", want: "image.jpeg"},
		{name: "fonts/interface.ETTF", want: "font.ttf"},
		{name: "worlds/nav.ntile", want: "bi.navmesh.ntile"},
		{name: "worlds/map.wst", want: "bi.world.wst"},
		{name: "texture.ktx", want: "image.ktx"},
		{name: "assets/texture.KTX2", want: "image.ktx2"},
		{name: "shaders/model.HLSL", want: "text.shader.hlsl"},
		{name: "shaders/shared.hlsli", want: "text.shader.hlsl"},
		{name: "shaders/effect.fx", want: "text.shader.hlsl"},
		{name: "shaders/effect.fxh", want: "text.shader.hlsl"},
		{name: "shaders/model.vert.hlsl", want: "text.shader.hlsl"},
		{name: "shaders/model.glsl", want: "text.shader.glsl"},
		{name: "shaders/model.geom", want: "text.shader.glsl"},
		{name: "shaders/model.tesc", want: "text.shader.glsl"},
		{name: "shaders/model.tese", want: "text.shader.glsl"},
		{name: "shaders/model.comp", want: "text.shader.glsl"},
		{name: "shaders/model.rgen", want: "text.shader.glsl"},
		{name: "shaders/model.rint", want: "text.shader.glsl"},
		{name: "shaders/model.rahit", want: "text.shader.glsl"},
		{name: "shaders/model.rchit", want: "text.shader.glsl"},
		{name: "shaders/model.rmiss", want: "text.shader.glsl"},
		{name: "shaders/model.rcall", want: "text.shader.glsl"},
		{name: "shaders/model.mesh.glsl", want: "text.shader.glsl"},
		{name: "shaders/model.task.GLSL", want: "text.shader.glsl"},
		{name: "assets/model.mesh", want: UnknownID},
		{name: "assets/model.task", want: UnknownID},
		{name: "shaders/model.vert", want: "text.shader.vert"},
		{name: "shaders/model.frag", want: "text.shader.frag"},
		{name: "shaders/model.cso", want: "bi.shader.dxbc"},
		{name: "x.xlsx", want: "application.xlsx"},
		{name: "x.P3D", want: "bi.p3d"},
		{name: "config.cpp", want: "bi.config.main.cpp"},
		{name: "folder/texHeaders.bin", want: "bi.texheaders"},
		{name: "mapgroupcluster.xml", want: "bi.ce.mapgroupcluster"},
		{name: "mapgroupcluster2.xml", want: "bi.ce.mapgroupcluster"},
		{name: "mapgroupcluster.exe", want: UnknownID},
		{name: "mapgroupcluster", want: UnknownID},
		{name: "mapgroupcluster.xml.bak", want: UnknownID},
		{name: "env/hare_territories.xml", want: "bi.ce.env.territories"},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := Analyze(testCase.name, nil, ProfileFast).Type; got != testCase.want {
				t.Fatalf("Analyze(%q) = %q, want %q", testCase.name, got, testCase.want)
			}
		})
	}
}

// TestAnalyzeEBO checks extension evidence with and without a shared PBO header.
func TestAnalyzeEBO(t *testing.T) {
	t.Parallel()

	const path = "archive.ebo"

	header := make([]byte, thoroughPrefixSize)
	copy(header, "\x00sreV")

	pathOnly := Result{
		Type:     "bi.ebo",
		ByPath:   "bi.ebo",
		Relation: RelationPathOnly,
	}
	for _, profile := range []Profile{ProfileFast, ProfileNormal} {
		if got := Analyze(path, header, profile); got != pathOnly {
			t.Errorf("Analyze profile %d = %+v, want %+v", profile, got, pathOnly)
		}
	}

	pathOnly.RequiredPrefix = thoroughPrefixSize
	if got := Probe(path, make([]byte, thoroughPrefixSize)); got != pathOnly {
		t.Errorf("Probe without a shared header = %+v, want %+v", got, pathOnly)
	}

	refined := pathOnly
	refined.ByContent = "bi.pbo"
	refined.ContentSource = ContentSourceMagic
	refined.Relation = RelationRefined

	if got := Probe(path, header); got != refined {
		t.Errorf("Probe with a shared header = %+v, want %+v", got, refined)
	}
}

// TestContextualRAPRefinements checks RAP content specializes compatible path classifications.
func TestContextualRAPRefinements(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		want         TypeID
		wantPath     TypeID
		wantRelation Relation
	}{
		{
			name:         "config.bin",
			want:         "bi.config.main.bin",
			wantPath:     "bi.config.main.bin",
			wantRelation: RelationConfirmed,
		},
		{
			name:         "mod.bin",
			want:         "bi.mod.bin",
			wantPath:     "bi.mod.bin",
			wantRelation: RelationConfirmed,
		},
		{
			name:         "surface.rvmat",
			want:         "bi.rvmat.bin",
			wantPath:     "bi.rvmat",
			wantRelation: RelationRefined,
		},
		{
			name:         "terrain.bisurf",
			want:         "bi.surface.bisurf.bin",
			wantPath:     "bi.surface.bisurf",
			wantRelation: RelationRefined,
		},
	}
	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			result := Probe(testCase.name, []byte{0, 'r', 'a', 'P'})
			if result.Type != testCase.want || result.ByPath != testCase.wantPath ||
				result.ByContent != "bi.rap" || result.Relation != testCase.wantRelation {
				t.Fatalf("result = %+v, want type %q and raw RAP content evidence", result, testCase.want)
			}
		})
	}
}

// TestRegistryCopiesAndMetadata checks public lookups are isolated from registry storage.
func TestRegistryCopiesAndMetadata(t *testing.T) {
	t.Parallel()

	typ, ok := Lookup("bi.rap")
	if !ok || typ.ID != "bi.rap" || !typ.Has(TraitBinary) {
		t.Fatalf("Lookup(bi.rap) = %+v, %v", typ, ok)
	}

	typ.Extensions[0] = "changed"
	again, _ := Lookup("bi.rap")

	if again.Extensions[0] != "rap" {
		t.Fatal("Lookup must return an independent extension slice")
	}

	registry := Registry()
	registry[0].Extensions[0] = "changed"

	if got, _ := Lookup("bi.rap"); got.Extensions[0] != "rap" {
		t.Fatal("Registry must return independent extension slices")
	}

	for _, record := range builtinRegistry.records {
		traits := record.typ.Traits & (TraitText | TraitBinary)
		if traits != TraitText && traits != TraitBinary {
			t.Errorf("type %q must have exactly one text/binary trait, got %b", record.typ.ID, traits)
		}
	}
}

// TestRegistryFormatTraits checks registered formats have the expected traits.
func TestRegistryFormatTraits(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		typeID TypeID
		want   Trait
		avoid  Trait
	}{
		{typeID: "bi.pbo", want: TraitBinary | TraitContainer | TraitArchive},
		{typeID: "bi.ebo", want: TraitBinary | TraitContainer | TraitArchive},
		{typeID: "bi.package.pak", want: TraitBinary | TraitContainer | TraitArchive},
		{typeID: "bi.audio.snd", want: TraitBinary | TraitAudio | TraitContainer},
		{typeID: "bi.world.smd", want: TraitBinary | TraitContainer},
		{typeID: "bi.navmesh.ntile", want: TraitBinary | TraitContainer},
		{typeID: "bi.world.wst", want: TraitBinary | TraitContainer},
		{typeID: "image.edds", want: TraitBinary | TraitImage | TraitContainer},
		{typeID: "image.ktx", want: TraitBinary | TraitImage | TraitContainer},
		{typeID: "image.ktx2", want: TraitBinary | TraitImage | TraitContainer},
		{typeID: "image.webp", want: TraitBinary | TraitImage | TraitContainer},
		{typeID: "audio.ogg", want: TraitBinary | TraitAudio | TraitContainer},
		{typeID: "audio.wav", want: TraitBinary | TraitAudio | TraitContainer},
		{typeID: "video.mp4", want: TraitBinary | TraitVideo | TraitContainer},
		{typeID: "model.glb", want: TraitBinary | TraitContainer},
		{typeID: "application.xls", want: TraitBinary | TraitContainer, avoid: TraitArchive},
		{typeID: "application.xlsx", want: TraitBinary | TraitContainer, avoid: TraitArchive},
		{typeID: "application.ods", want: TraitBinary | TraitContainer, avoid: TraitArchive},
		{typeID: "bi.p3d.mlod", want: TraitBinary | TraitSource},
		{typeID: "bi.p3d.odol", want: TraitBinary | TraitCompiled},
		{typeID: "bi.wrp.8wvr", want: TraitBinary | TraitSource},
		{typeID: "bi.wrp.oprw", want: TraitBinary | TraitCompiled},
		{typeID: "bi.rvmat", want: TraitText | TraitSource},
		{typeID: "bi.rvmat.bin", want: TraitBinary | TraitCompiled},
		{typeID: "bi.surface.bisurf", want: TraitText | TraitSource},
		{typeID: "bi.surface.bisurf.bin", want: TraitBinary | TraitCompiled},
		{typeID: "bi.config.main.cpp", want: TraitText | TraitSource},
		{typeID: "bi.config.main.bin", want: TraitBinary | TraitCompiled},
		{typeID: "bi.mod.cpp", want: TraitText | TraitSource},
		{typeID: "bi.mod.bin", want: TraitBinary | TraitCompiled},
		{typeID: "bi.shader.dxbc", want: TraitBinary | TraitCompiled},
		{typeID: "text.shader.hlsl", want: TraitText | TraitSource, avoid: TraitBinary | TraitCompiled},
		{typeID: "text.shader.glsl", want: TraitText | TraitSource, avoid: TraitBinary | TraitCompiled},
		{typeID: "bi.object.xob", want: TraitBinary | TraitCompiled},
		{typeID: "text.sqf", want: TraitText | TraitSource},
		{typeID: "application.sqfc", want: TraitBinary | TraitCompiled},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(string(testCase.typeID), func(t *testing.T) {
			t.Parallel()

			typ, ok := Lookup(testCase.typeID)
			if !ok {
				t.Fatalf("Lookup(%q) did not find a registry type", testCase.typeID)
			}

			if got := typ.Traits & testCase.want; got != testCase.want {
				t.Fatalf("traits for %q = %#x, missing %#x", testCase.typeID, typ.Traits, testCase.want&^got)
			}

			if got := typ.Traits & testCase.avoid; got != 0 {
				t.Fatalf("traits for %q = %#x, unexpectedly has %#x", testCase.typeID, typ.Traits, got)
			}
		})
	}
}

// TestStructuredProbeCapabilities
// checks structured probes stay bounded and reference registered types.
func TestStructuredProbeCapabilities(t *testing.T) {
	t.Parallel()

	if builtinRegistry.thoroughPrefix != thoroughPrefixSize {
		t.Fatalf("compiled thorough prefix = %d, want %d", builtinRegistry.thoroughPrefix, thoroughPrefixSize)
	}

	if err := validateStructuredProbeCapabilities(&builtinRegistry); err != nil {
		t.Fatalf("validate structured probes: %v", err)
	}

	for _, capability := range builtinRegistry.structuredProbeCapabilities {
		if capability.requiredPrefix < 1 || capability.requiredPrefix > thoroughPrefixSize {
			t.Errorf("probe %d prefix requirement = %d, outside bounds", capability.kind, capability.requiredPrefix)
		}

		for _, target := range capability.targets {
			if _, ok := Lookup(target.typeID); !ok {
				t.Errorf("probe %d references unregistered type %q", capability.kind, target.typeID)
			}
		}
	}
}

// TestRegistryThoroughPrefixExcludesVerifyOnlyProbes
// checks discovery budgets and signature order with path-only verifiers present.
func TestRegistryThoroughPrefixExcludesVerifyOnlyProbes(t *testing.T) {
	t.Parallel()

	pathRecord := registryRecord{typ: Type{
		ID:          "test.path",
		MIME:        "application/octet-stream",
		Description: "Path-scoped verifier target",
		Extensions:  []string{"path"},
		Traits:      TraitBinary,
	}}
	discoveryRecord := registryRecord{
		typ: Type{
			ID:          "test.discovered",
			MIME:        "application/octet-stream",
			Description: "Globally discoverable type",
			Extensions:  []string{"discovered"},
			Traits:      TraitBinary,
		},
		magic: [][]byte{[]byte("DISC"), []byte("DISCOVER")},
	}
	staticVerifierRecord := registryRecord{
		typ: Type{
			ID:          "test.static-verifier",
			MIME:        "application/octet-stream",
			Description: "Path-scoped static verifier",
			Extensions:  []string{"verify"},
			Traits:      TraitBinary,
		},
		magic:      [][]byte{make([]byte, 64)},
		magicScope: probeVerify,
	}
	structuredVerifier := structuredProbeCapability{
		kind:           structuredProbeMP3,
		scope:          probeVerify,
		requiredPrefix: 32,
		source:         ContentSourceStructure,
		targets: []structuredProbeTarget{{
			typeID:       "test.path",
			verifyPrefix: 32,
		}},
	}

	registry, err := buildRegistry(
		[]registryRecord{pathRecord, discoveryRecord, staticVerifierRecord},
		nil,
		nil,
		nil,
		nil,
		nil,
		[]structuredProbeCapability{structuredVerifier},
	)
	if err != nil {
		t.Fatalf("buildRegistry() error = %v", err)
	}

	if registry.thoroughPrefix != len(discoveryRecord.magic[1]) {
		t.Fatalf(
			"thorough prefix = %d, want discovery prefix %d",
			registry.thoroughPrefix,
			len(discoveryRecord.magic[1]),
		)
	}

	group := registry.magicByFirstByte['D']
	if len(group) != 2 || string(group[0].signature) != "DISCOVER" || string(group[1].signature) != "DISC" {
		t.Fatalf("discovery signatures = %+v, want the longer signature first", group)
	}

	if got := registry.verifierRequiredPrefix[pathRecord.typ.ID]; got != 32 {
		t.Fatalf("path verifier prefix = %d, want 32", got)
	}

	if got := registry.verifierRequiredPrefix[staticVerifierRecord.typ.ID]; got != 64 {
		t.Fatalf("static verifier prefix = %d, want 64", got)
	}
}

// TestCompiledVerifierRequiredPrefixes
// checks registry compilation records each verifier's byte requirement.
func TestCompiledVerifierRequiredPrefixes(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		typeID TypeID
		want   int
	}{
		{typeID: "image.png", want: 8},
		{typeID: "image.dds", want: 148},
		{typeID: "image.edds", want: 148},
		{typeID: "bi.pbo", want: 21},
		{typeID: "bi.ebo", want: 0},
		{typeID: "model.glb", want: 8},
		{typeID: "model.blend", want: 0},
		{typeID: "model.fbx", want: 0},
		{typeID: "application.mdmp", want: 6},
		{typeID: "bi.package.pak", want: 12},
		{typeID: "bi.animation.anm", want: 16},
		{typeID: "bi.config.main.bin", want: 4},
		{typeID: "bi.mod.bin", want: 4},
		{typeID: "text.cfg", want: 0},
		{typeID: "text.xml", want: 0},
		{typeID: "bi.rvmat", want: 0},
		{typeID: "bi.surface.bisurf", want: 0},
		{typeID: "text.sqf", want: 0},
		{typeID: "text.shader.hlsl", want: 0},
		{typeID: "text.shader.glsl", want: 0},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(string(testCase.typeID), func(t *testing.T) {
			t.Parallel()

			if got := builtinRegistry.verifierRequiredPrefix[testCase.typeID]; got != testCase.want {
				t.Fatalf("verifier prefix for %q = %d, want %d", testCase.typeID, got, testCase.want)
			}
		})
	}
}

// TestStructuredProbeEvidenceSource checks container and frame probes report structural evidence.
func TestStructuredProbeEvidenceSource(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		data []byte
		want TypeID
	}{
		{
			name: "FORM",
			data: []byte("FORM\x01\x3c\x74\x09PAC1HEAD"),
			want: "bi.package.pak",
		},
		{
			name: "RIFF",
			data: []byte("RIFF\x24\x00\x00\x00WAVE"),
			want: "audio.wav",
		},
		{
			name: "MP4",
			data: []byte{0, 0, 0, 24, 'f', 't', 'y', 'p', 'i', 's', 'o', 'm'},
			want: "video.mp4",
		},
		{
			name: "DDS",
			data: makeDDSFixture("DXT1", 128),
			want: "image.dds",
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			result := Probe("", testCase.data)
			if result.ByContent != testCase.want || result.ContentSource != ContentSourceStructure {
				t.Fatalf("Probe result = %+v, want structured evidence for %q", result, testCase.want)
			}
		})
	}

	frame := Analyze("track.mp3", []byte{0xFF, 0xFB, 0x90, 0x64}, ProfileThorough)
	if frame.ByContent != "audio.mp3" || frame.ContentSource != ContentSourceStructure {
		t.Fatalf("MP3 frame verification = %+v, want structured evidence for audio.mp3", frame)
	}

	tagged := Probe("", []byte("ID3\x04\x00\x00"))
	if tagged.ByContent != "audio.mp3" || tagged.ContentSource != ContentSourceMagic {
		t.Fatalf("ID3 result = %+v, want static magic evidence", tagged)
	}
}

// TestBuildRegistryRejectsInvalidDefinitions
// checks registry compilation rejects malformed and duplicate entries.
func TestBuildRegistryRejectsInvalidDefinitions(t *testing.T) {
	t.Parallel()

	valid := func(id TypeID, extension string) registryRecord {
		return registryRecord{typ: Type{
			ID:          id,
			MIME:        "application/octet-stream",
			Description: "Test type",
			Extensions:  []string{extension},
			Traits:      TraitBinary,
		}}
	}

	testCases := []struct {
		name        string
		definitions []registryRecord
		fileNames   map[string]string
	}{
		{
			name:        "duplicate IDs",
			definitions: []registryRecord{valid("test.one", "one"), valid("TEST.ONE", "two")},
		},
		{
			name:        "duplicate extensions",
			definitions: []registryRecord{valid("test.one", "same"), valid("test.two", "same")},
		},
		{
			name: "missing text or binary trait",
			definitions: []registryRecord{{typ: Type{
				ID:          "test.one",
				MIME:        "application/octet-stream",
				Description: "Test type",
			}}},
		},
		{
			name:        "unknown filename target",
			definitions: []registryRecord{valid("test.one", "one")},
			fileNames:   map[string]string{"config.bin": "missing.type"},
		},
		{
			name:        "duplicate signatures",
			definitions: []registryRecord{valid("test.one", "one"), valid("test.two", "two")},
		},
	}
	testCases[len(testCases)-1].definitions[0].magic = [][]byte{[]byte("MAGIC")}
	testCases[len(testCases)-1].definitions[1].magic = [][]byte{[]byte("MAGIC")}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := buildRegistry(testCase.definitions, testCase.fileNames, nil, nil, nil, nil, nil)
			if err == nil || !errors.Is(err, errInvalidRegistry) {
				t.Fatalf("buildRegistry error = %v, want invalid registry error", err)
			}
		})
	}
}

// TestBuildRegistryRejectsInvalidNormalProbes
// checks path-scoped probes meet profile and type constraints.
func TestBuildRegistryRejectsInvalidNormalProbes(t *testing.T) {
	t.Parallel()

	pathRecord := registryRecord{typ: Type{
		ID:          "test.base",
		Family:      "test.family",
		MIME:        "application/octet-stream",
		Description: "Generic type",
		Extensions:  []string{"base"},
		Traits:      TraitBinary,
	}}
	contentRecord := registryRecord{
		typ: Type{
			ID:          "test.child",
			Family:      "test.family",
			MIME:        "application/octet-stream",
			Description: "Specific type",
			Extensions:  []string{"child"},
			Traits:      TraitBinary,
		},
		magic:       [][]byte{[]byte("MAGC")},
		specificity: 1,
	}

	testCases := []struct {
		name         string
		pathType     TypeID
		contentTypes []TypeID
		required     int
		content      registryRecord
	}{
		{
			name:         "unknown path",
			pathType:     "missing.path",
			contentTypes: []TypeID{"test.child"},
			required:     4,
			content:      contentRecord,
		},
		{
			name:         "unbounded requirement",
			pathType:     "test.base",
			contentTypes: []TypeID{"test.child"},
			required:     thoroughPrefixSize + 1,
			content:      contentRecord,
		},
		{
			name:         "undersized requirement",
			pathType:     "test.base",
			contentTypes: []TypeID{"test.child"},
			required:     3,
			content:      contentRecord,
		},
		{
			name:         "content without signature",
			pathType:     "test.base",
			contentTypes: []TypeID{"test.child"},
			required:     4,
			content:      registryRecord{typ: contentRecord.typ},
		},
		{
			name:         "incompatible family",
			pathType:     "test.base",
			contentTypes: []TypeID{"test.child"},
			required:     4,
			content: registryRecord{
				typ: Type{
					ID:          "test.child",
					Family:      "other.family",
					MIME:        "application/octet-stream",
					Description: "Specific type",
					Extensions:  []string{"child"},
					Traits:      TraitBinary,
				},
				magic:       [][]byte{[]byte("MAGC")},
				specificity: 1,
			},
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := buildRegistry(
				[]registryRecord{pathRecord, testCase.content},
				nil,
				nil,
				nil,
				[]normalProbeCapability{{
					pathType:       testCase.pathType,
					scope:          probeRefine,
					contentTypes:   testCase.contentTypes,
					requiredPrefix: testCase.required,
				}},
				nil,
				nil,
			)
			if err == nil || !errors.Is(err, errInvalidRegistry) {
				t.Fatalf("buildRegistry error = %v, want invalid registry error", err)
			}
		})
	}
}

// TestBuildRegistryRejectsIncompatibleContextualRefinement
// checks refinements stay within compatible type families.
func TestBuildRegistryRejectsIncompatibleContextualRefinement(t *testing.T) {
	t.Parallel()

	definitions := []registryRecord{
		{typ: Type{
			ID:          "test.path",
			Family:      "test.path-family",
			MIME:        "application/octet-stream",
			Description: "Path type",
			Extensions:  []string{"path"},
			Traits:      TraitBinary,
		}},
		{typ: Type{
			ID:          "test.content",
			Family:      "test.content-family",
			MIME:        "application/octet-stream",
			Description: "Content type",
			Extensions:  []string{"content"},
			Traits:      TraitBinary,
		}},
		{typ: Type{
			ID:          "test.target",
			Family:      "test.target-family",
			MIME:        "application/octet-stream",
			Description: "Incompatible contextual target",
			Extensions:  []string{"target"},
			Traits:      TraitBinary,
		}},
	}
	contextual := map[contextualRefinementKey]TypeID{
		{pathType: "test.path", contentType: "test.content"}: "test.target",
	}

	_, err := buildRegistry(definitions, nil, nil, contextual, nil, nil, nil)
	if err == nil || !errors.Is(err, errInvalidRegistry) {
		t.Fatalf("buildRegistry error = %v, want invalid contextual refinement error", err)
	}
}

// makeDDSFixture encodes a 4x4 BC1 texture header surrounded by the requested prefix budget.
func makeDDSFixture(fourCC string, size int) []byte {
	prefix := make([]byte, size)
	copy(prefix[:4], "DDS ")

	prefix[4] = 124    // DDS_HEADER size.
	prefix[8] = 0x07   // DDSD_CAPS | DDSD_HEIGHT | DDSD_WIDTH.
	prefix[9] = 0x10   // DDSD_PIXELFORMAT.
	prefix[12] = 4     // Height.
	prefix[16] = 4     // Width.
	prefix[76] = 32    // DDS_PIXELFORMAT size.
	prefix[80] = 4     // DDPF_FOURCC.
	prefix[109] = 0x10 // DDSCAPS_TEXTURE.
	copy(prefix[84:88], fourCC)

	if fourCC == "DX10" {
		prefix[128] = 71 // DXGI_FORMAT_BC1_UNORM.
		prefix[132] = 3  // D3D10_RESOURCE_DIMENSION_TEXTURE2D.
		prefix[140] = 1  // Array size.
	}

	return prefix
}
