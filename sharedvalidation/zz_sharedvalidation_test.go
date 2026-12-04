package sharedvalidation

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/TubarrApp/gocommon/sharedconsts"
	"github.com/TubarrApp/gocommon/sharedtemplates"
)

// ******************************** Containers ****************************************************************************************

// TestValidateCodecsForContainer tests that codecs a container can't hold are refused, naming where they fit.
func TestValidateCodecsForContainer(t *testing.T) {
	for _, c := range []struct {
		ext           string
		video, audio  []string
		wantErr, hint string
	}{
		{ext: "webm", video: []string{"vp9"}, audio: []string{"opus"}},
		{ext: ".MKV", video: []string{"h264", "hevc:h264"}, audio: []string{"aac"}},
		{ext: "mp4", video: []string{"copy"}, audio: []string{"copy", ""}},
		{ext: "xyz", video: []string{"h264"}}, // Containers missing from the tables aren't checked.
		{ext: "webm", video: []string{"h264"}, wantErr: `video codec "h264" can't go in a .webm file`, hint: ".mp4"},
		{ext: "webm", video: []string{"vp9:libx264"}, wantErr: `video codec "h264"`},
		{ext: "webm", audio: []string{"aac"}, wantErr: `audio codec "aac" can't go in a .webm file`, hint: ".mp4"},
		{ext: "mkv", audio: []string{"dts", "truehd"}},
		{ext: "webm", audio: []string{"truehd"}, wantErr: `audio codec "truehd" can't go in a .webm file`, hint: ".mkv"},
		{ext: "mp4", video: []string{"bogus"}, wantErr: `video codec "bogus" is not valid`},

		// A "?" after the target is read past.
		{ext: "webm", video: []string{"av1?", "h264:vp9 ?"}, audio: []string{"opus?"}},
		{ext: "webm", video: []string{"vp9:h264?"}, wantErr: `video codec "h264" can't go in a .webm file`, hint: ".mp4"},
	} {
		err := ValidateCodecsForContainer(c.ext, c.video, c.audio)
		switch {
		case c.wantErr == "" && err != nil:
			t.Errorf("%s %v %v: %v", c.ext, c.video, c.audio, err)
		case c.wantErr != "" && (err == nil || !strings.Contains(err.Error(), c.wantErr) || !strings.Contains(err.Error(), c.hint)):
			t.Errorf("%s %v %v: got %v, want %q naming %q", c.ext, c.video, c.audio, err, c.wantErr, c.hint)
		}
	}
}

// TestFittingCodecs tests that the codecs a container can hold are listed, most preferred first.
func TestFittingCodecs(t *testing.T) {
	for _, c := range []struct {
		name      string
		got, want []string
	}{
		{"webm video", FittingVideoCodecs(".webm"), []string{sharedconsts.VCodecVP9, sharedconsts.VCodecVP8, sharedconsts.VCodecAV1}},
		{"webm audio", FittingAudioCodecs(".webm"), []string{sharedconsts.ACodecOpus, sharedconsts.ACodecVorbis}},
		{"mp4 video", FittingVideoCodecs(".mp4"), []string{sharedconsts.VCodecH264, sharedconsts.VCodecHEVC, sharedconsts.VCodecVP9, sharedconsts.VCodecMPEG2, sharedconsts.VCodecAV1}},
		{"ogm video", FittingVideoCodecs(".ogm"), []string{sharedconsts.VCodecVP8}},
		{"rm video", FittingVideoCodecs(".rm"), nil},
		{"avi audio", FittingAudioCodecs(".avi"), []string{sharedconsts.ACodecAAC, sharedconsts.ACodecMP3, sharedconsts.ACodecAC3,
			sharedconsts.ACodecMP2, sharedconsts.ACodecPCM}},
	} {
		if !slices.Equal(c.got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, c.got, c.want)
		}
	}
}

// TestValidateFFmpegOutputExt tests that known containers are accepted as output, and unknown ones refused.
func TestValidateFFmpegOutputExt(t *testing.T) {
	for _, ext := range []string{"webm", "ogm", "ts", "m4v"} {
		if _, err := ValidateFFmpegOutputExt(ext); err != nil {
			t.Errorf("ValidateFFmpegOutputExt(%q): %v", ext, err)
		}
	}
	for _, ext := range []string{"xyz", "rm", "rmvb"} {
		if _, err := ValidateFFmpegOutputExt(ext); err == nil {
			t.Errorf("ValidateFFmpegOutputExt(%q) accepted it", ext)
		}
	}
}

// TestContainerTablesListValidCodecs tests that every codec in the tables is a valid one.
func TestContainerTablesListValidCodecs(t *testing.T) {
	for ext, codecs := range sharedconsts.ContainerCompatibleVideoCodecs {
		for _, c := range codecs {
			if _, ok := sharedconsts.ValidVideoCodecs[c]; !ok {
				t.Errorf("%s lists unknown video codec %q", ext, c)
			}
		}
	}
	for ext, codecs := range sharedconsts.ContainerCompatibleAudioCodecs {
		for _, c := range codecs {
			if _, ok := sharedconsts.ValidAudioCodecs[c]; !ok {
				t.Errorf("%s lists unknown audio codec %q", ext, c)
			}
		}
	}
}

// ******************************** Validation ****************************************************************************************

// Codecs ------------------------------------------------------------------------------------

func TestValidateVideoCodec(t *testing.T) {
	tests := []struct {
		in     string
		expect string
		ok     bool
	}{
		{"x264", sharedconsts.VCodecH264, true},
		{"libx265", sharedconsts.VCodecHEVC, true},
		{"av01", sharedconsts.VCodecAV1, true},
		{"vp09", sharedconsts.VCodecVP9, true},
		{sharedconsts.VCodecH264, sharedconsts.VCodecH264, true},
		{"", "", true},
		{"invalid", "", false},
	}

	for _, tt := range tests {
		out, err := ValidateVideoCodec(tt.in)
		if tt.ok && err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if !tt.ok && err == nil {
			t.Errorf("expected error for %q", tt.in)
		}
		if out != tt.expect {
			t.Errorf("expected %q got %q", tt.expect, out)
		}
	}
}

func FuzzValidateVideoCodec(f *testing.F) {
	f.Add("")
	for k := range sharedconsts.ValidVideoCodecs {
		f.Add(k)
	}
	for k := range sharedconsts.VideoCodecAlias {
		f.Add(k)
	}

	f.Fuzz(func(t *testing.T, a string) {
		fmt.Printf("Testing input %q", a)
		out, err := ValidateVideoCodec(a)
		if err != nil {
			if out != "" {
				t.Fatalf("Got non-empty output %q despite error: %v", out, err)
			}
		}

		if out == "" {
			return
		}

		if _, ok := sharedconsts.ValidVideoCodecs[out]; !ok {
			t.Fatalf("Input %q gave invalid output string %q", a, out)
		}
	})
}

func TestValidateOutputExt(t *testing.T) {
	tests := []struct {
		in     string
		expect string
		ok     bool
	}{
		{sharedconsts.ExtMP4, sharedconsts.ExtMP4, true},
		{"mp4", sharedconsts.ExtMP4, true},
		{sharedconsts.ExtOGV, sharedconsts.ExtOGV, true},
		{"rm", "", false},
		{"    MP4   ", sharedconsts.ExtMP4, true},
		{"    JUNK   ", "", false},
	}

	for _, tt := range tests {
		out, err := ValidateFFmpegOutputExt(tt.in)
		if tt.ok && err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if !tt.ok && err == nil {
			t.Errorf("expected error for %q", tt.in)
		}
		if out != tt.expect {
			t.Errorf("expected %q got %q", tt.expect, out)
		}
	}
}

func TestValidateVideoCodecWithAccel(t *testing.T) {
	tests := []struct {
		codec     string
		accelType string
		expect    string
		ok        bool
	}{
		// Pass states.
		{"x264", sharedconsts.AccelTypeAMF, sharedconsts.VCodecH264, true},
		{"libx265", sharedconsts.AccelTypeAuto, sharedconsts.VCodecHEVC, true},
		{sharedconsts.VCodecAV1, "", sharedconsts.VCodecAV1, true},
		{"vp09", "", sharedconsts.VCodecVP9, true},
		{"", "", "", true},

		// Fail states.
		{"invalid", "", "", false},
		{"", sharedconsts.AccelTypeCuda, "", false},
	}

	for _, tt := range tests {
		out, err := ValidateVideoCodecWithAccel(tt.codec, tt.accelType)

		if tt.ok && err != nil {
			t.Errorf("unexpected error for %#v: %v", tt, err)
		}
		if !tt.ok && err == nil {
			t.Errorf("expected error for %#v", tt)
		}
		if out != tt.expect {
			t.Errorf("expected %q got %q", tt.expect, out)
		}
	}
}

func TestValidateAudioCodec(t *testing.T) {
	tests := []struct {
		in     string
		expect string
		ok     bool
	}{
		// Pass states.
		{sharedconsts.ACodecMP3, sharedconsts.ACodecMP3, true},
		{"libmp3lame", sharedconsts.ACodecMP3, true},
		{"libopus", sharedconsts.ACodecOpus, true},
		{"libvorbis", sharedconsts.ACodecVorbis, true},
		{"wave", sharedconsts.ACodecWAV, true},
		{"", "", true},

		// Fail states.
		{"badcodec", "", false},
	}

	for _, tt := range tests {
		out, err := ValidateAudioCodec(tt.in)
		if tt.ok && err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if !tt.ok && err == nil {
			t.Errorf("expected error for %q", tt.in)
		}
		if out != tt.expect {
			t.Errorf("expected %q got %q", tt.expect, out)
		}
	}
}

func FuzzValidateAudioCodec(f *testing.F) {
	f.Add("")
	for k := range sharedconsts.ValidAudioCodecs {
		f.Add(k)
	}
	for k := range sharedconsts.AudioCodecAlias {
		f.Add(k)
	}

	f.Fuzz(func(t *testing.T, a string) {
		fmt.Printf("Testing input %q", a)
		out, err := ValidateAudioCodec(a)
		if err != nil {
			if out != "" {
				t.Fatalf("Got non-empty output %q despite error: %v", out, err)
			}
		}

		if out == "" {
			return
		}

		if _, ok := sharedconsts.ValidAudioCodecs[out]; !ok {
			t.Fatalf("Input %q gave invalid output string %q", a, out)
		}
	})
}

// TestPCMAliases tests PCM's sample formats normalize to one codec, however they're written.
func TestPCMAliases(t *testing.T) {
	for _, a := range []string{"pcm_s16le", "pcm_s24le", "pcm_f32le", "pcm_s16be", "pcm_u8", "pcms16le", "pcm-f32le"} {
		if got, err := ValidateAudioCodec(a); err != nil || got != sharedconsts.ACodecPCM {
			t.Errorf("ValidateAudioCodec(%q) = %q, %v, want %q", a, got, err, sharedconsts.ACodecPCM)
		}
	}
}

// TestNoCodecAliases tests aliases for no codec give a blank codec rather than an error.
func TestNoCodecAliases(t *testing.T) {
	for _, c := range []string{"", " ", "auto", "none", "Automatic", "automated"} {
		if got, err := ValidateVideoCodec(c); err != nil || got != "" {
			t.Errorf("ValidateVideoCodec(%q) = %q, %v, want blank", c, got, err)
		}
		if got, err := ValidateAudioCodec(c); err != nil || got != "" {
			t.Errorf("ValidateAudioCodec(%q) = %q, %v, want blank", c, got, err)
		}
	}
	if _, err := ValidateVideoCodecWithAccel("none", sharedconsts.AccelTypeCuda); err == nil {
		t.Error("a GPU should still require a codec")
	}
}

// TestOSSupportsAccelType tests VideoToolbox only counts as supported on Mac, and "auto" everywhere.
func TestOSSupportsAccelType(t *testing.T) {
	if got, want := OSSupportsAccelType(sharedconsts.AccelTypeVideoToolbox), runtime.GOOS == "darwin"; got != want {
		t.Errorf("videotoolbox supported = %v, want %v", got, want)
	}
	if !OSSupportsAccelType(sharedconsts.AccelTypeAuto) {
		t.Error("auto should be supported on every OS")
	}
}

func TestValidateGPUAccelType(t *testing.T) {
	out, err := ValidateGPUAccelType(sharedconsts.AccelTypeCuda)
	if err != nil || out != sharedconsts.AccelTypeCuda {
		t.Errorf("expected nvidia (got error? %v)", err)
	}

	out, err = ValidateGPUAccelType("nvenc")
	if err != nil || out != sharedconsts.AccelTypeCuda {
		t.Errorf("expected nvidia (got error? %v)", err)
	}

	out, err = ValidateGPUAccelType("vAaPi")
	if err != nil || out != sharedconsts.AccelTypeVAAPI {
		t.Errorf("expected vaapi (got error? %v)", err)
	}

	_, err = ValidateGPUAccelType("badtype")
	if err == nil {
		t.Errorf("expected failure for invalid accel")
	}

	_, err = ValidateGPUAccelType("")
	if err == nil {
		t.Errorf("expected failure for blank accel")
	}
}

func FuzzValidateGPUAccelType(f *testing.F) {
	f.Add("")
	for k := range sharedconsts.ValidGPUAccelTypes {
		f.Add(k)
	}
	for k := range sharedconsts.AccelAlias {
		f.Add(k)
	}

	f.Fuzz(func(t *testing.T, a string) {
		fmt.Printf("Testing input %q", a)
		out, err := ValidateGPUAccelType(a)
		if err != nil {
			if out != "" {
				t.Fatalf("Got non-empty output %q despite error: %v", out, err)
			}
		}

		if out == "" {
			return
		}

		if _, ok := sharedconsts.ValidGPUAccelTypes[out]; !ok {
			t.Fatalf("Input %q gave invalid output string %q", a, out)
		}
	})
}

// Filesystem --------------------------------------------------------------------------------

func TestValidateDirectory(t *testing.T) {
	now := time.Now()
	tmp := filepath.Join(os.TempDir(), "sv_test_dir"+now.String())
	t.Cleanup(func() {
		_ = os.RemoveAll(tmp)
	})

	// Valid template directory.
	validTemplateTmp := filepath.Join(os.TempDir(), "{{channel_name}}", "{{year}}")
	if hasTemplating, _, err := ValidateDirectory(validTemplateTmp, false, sharedtemplates.AllTemplatesMap); !hasTemplating || err != nil {
		t.Errorf("expected template detection and pass")
	}

	// Tags with spaces and capitals, as the template parsers accept them.
	spacedTemplateTmp := filepath.Join(os.TempDir(), "{{ Channel_Name }}")
	if hasTemplating, _, err := ValidateDirectory(spacedTemplateTmp, false, sharedtemplates.AllTemplatesMap); !hasTemplating || err != nil {
		t.Errorf("expected spaced, capitalised tag to pass, got %v", err)
	}

	// Invalid template directory.
	invalidTemplateTmp := filepath.Join(os.TempDir(), "{{channel_name}}", "{{BOGUS}}")
	if hasTemplating, _, err := ValidateDirectory(invalidTemplateTmp, false, sharedtemplates.AllTemplatesMap); !hasTemplating || err == nil {
		t.Errorf("expected template detection and fail")
	}

	// A stray delimiter, which the template parsers refuse.
	strayTemplateTmp := filepath.Join(os.TempDir(), "a}}b", "{{year}}")
	if hasTemplating, _, err := ValidateDirectory(strayTemplateTmp, false, sharedtemplates.AllTemplatesMap); !hasTemplating || err == nil {
		t.Errorf("expected a stray delimiter to fail")
	}

	// Empty directory.
	if _, _, err := ValidateDirectory("", false, sharedtemplates.AllTemplatesMap); err == nil {
		t.Errorf("expected error for empty directory")
	}

	// Invalid directory.
	if _, _, err := ValidateDirectory(tmp, false, sharedtemplates.AllTemplatesMap); err == nil {
		t.Errorf("expected error")
	}

	// Creates directory.
	if _, _, err := ValidateDirectory(tmp, true, sharedtemplates.AllTemplatesMap); err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// Directory should now exist.
	if _, _, err := ValidateDirectory(tmp, false, sharedtemplates.AllTemplatesMap); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestValidateFile(t *testing.T) {
	now := time.Now()
	tmp := filepath.Join(os.TempDir(), "sv_test_file.txt"+now.String())
	t.Cleanup(func() {
		_ = os.RemoveAll(tmp)
	})

	// Valid template directory.
	validTemplateTmp := filepath.Join(os.TempDir(), "{{channel_name}}", "{{year}}", "sv_test_file.txt"+now.String())
	if hasTemplating, _, err := ValidateDirectory(validTemplateTmp, false, sharedtemplates.AllTemplatesMap); !hasTemplating || err != nil {
		t.Errorf("expected pass")
	}

	// Invalid template directory.
	invalidTemplateTmp := filepath.Join(os.TempDir(), "{{channel_name}}", "{{BOGUS}}", "sv_test_file.txt"+now.String())
	if hasTemplating, _, err := ValidateDirectory(invalidTemplateTmp, false, sharedtemplates.AllTemplatesMap); !hasTemplating || err == nil {
		t.Errorf("expected fail")
	}

	// Non-existent path.
	if _, _, err := ValidateFile(tmp, false, sharedtemplates.AllTemplatesMap); err == nil {
		t.Errorf("expected error")
	}

	// Creates non-existent file.
	if _, _, err := ValidateFile(tmp, true, sharedtemplates.AllTemplatesMap); err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// File should now exist.
	if _, _, err := ValidateFile(tmp, false, sharedtemplates.AllTemplatesMap); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestIsHTTPURL(t *testing.T) {
	for s, want := range map[string]bool{
		"https://example.com/a.jpg": true,
		"http://example.com":        true,
		"HTTPS://example.com":       true,
		"ftp://example.com/a.jpg":   false,
		"https://":                  false,
		"/home/user/a.jpg":          false,
		"example.com/a.jpg":         false,
		"https://exa mple.com/%zz":  false,
		"":                          false,
	} {
		if got := IsHTTPURL(s); got != want {
			t.Errorf("IsHTTPURL(%q) = %t, want %t", s, got, want)
		}
	}
}

func TestValidateThumbnail(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "thumb.jpg")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	for in, ok := range map[string]bool{
		"https://example.com/a.jpg":       true,
		file:                              true,
		dir:                               false, // Not a file.
		filepath.Join(dir, "missing.jpg"): false,
	} {
		if err := ValidateThumbnail(in); (err == nil) != ok {
			t.Errorf("ValidateThumbnail(%q) = %v, want ok %t", in, err, ok)
		}
	}
}

func TestGetRenameFlag(t *testing.T) {
	tests := []struct {
		in     string
		expect string
	}{
		// Passthrough.
		{sharedconsts.RenameFixesOnly, sharedconsts.RenameFixesOnly},
		{sharedconsts.RenameSkip, sharedconsts.RenameSkip},

		// Aliases.
		{"fixed", sharedconsts.RenameFixesOnly},
		{"none", sharedconsts.RenameSkip},
		{"", ""},
		{"INVALID", ""},
	}

	for _, tt := range tests {
		flag := GetRenameFlag(tt.in)
		if flag != tt.expect {
			t.Fatalf("unexpected flag: sent %q, want %q, got: %q", tt.in, tt.expect, flag)
		}
	}
}

// Media -------------------------------------------------------------------------------------

func TestValidateMaxResolution(t *testing.T) {
	tests := []struct {
		in, want string
		wantErr  bool
	}{
		{"", "", false},
		{"1080", "1080", false},
		{" 720P ", "720", false},
		{"4K", "2160", false},
		{"8k", "4320", false},
		{"0144", "144", false},
		{"0", "", true},
		{"-720", "", true},
		{"hd", "", true},
		{"1080i", "1080", false},
	}
	for _, tt := range tests {
		got, err := ValidateMaxResolution(tt.in)
		if (err != nil) != tt.wantErr || got != tt.want {
			t.Errorf("ValidateMaxResolution(%q) = %q, %v; want %q, error %v", tt.in, got, err, tt.want, tt.wantErr)
		}
	}
}

func TestValidateTranscodeQuality(t *testing.T) {
	tests := []struct {
		codec, in, expect string
		wantErr           bool
	}{
		{sharedconsts.VCodecH264, "25", "25", false},
		{sharedconsts.VCodecHEVC, "60", "51", false},
		{sharedconsts.VCodecAV1, "60", "60", false},
		{sharedconsts.VCodecAV1, "100", "63", false},
		{sharedconsts.VCodecH264, "-5", "0", false},
		{sharedconsts.VCodecVP8, "0", "4", false},
		{sharedconsts.VCodecVP8, "3", "4", false},
		{sharedconsts.VCodecVP8, "4", "4", false},
		{sharedconsts.VCodecVP8, "99", "63", false},
		{sharedconsts.VCodecVP9, "0", "0", false},
		{sharedconsts.VCodecH264, "abc", "", true},
		{sharedconsts.VCodecMPEG2, "20", "", true},
		{sharedconsts.VCodecMPEG2, "", "", false},
	}

	for _, tt := range tests {
		out, err := ValidateTranscodeQuality(tt.codec, tt.in)
		if (err != nil) != tt.wantErr || out != tt.expect {
			t.Errorf("ValidateTranscodeQuality(%q, %q) = %q, %v; want %q, error %v", tt.codec, tt.in, out, err, tt.expect, tt.wantErr)
		}
	}
}

// TestValidateTranscodeMinSaving tests a minimum saving is a whole percent from 0 to 99, saved without its "%".
func TestValidateTranscodeMinSaving(t *testing.T) {
	for in, want := range map[string]string{"": "", " ": "", "20": "20", " 25% ": "25", "0": "0", "99": "99", "07": "7"} {
		if got, err := ValidateTranscodeMinSaving(in); err != nil || got != want {
			t.Errorf("ValidateTranscodeMinSaving(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"100", "-1", "abc", "2.5", "20%%", "%"} {
		if got, err := ValidateTranscodeMinSaving(in); err == nil {
			t.Errorf("ValidateTranscodeMinSaving(%q) = %q, want an error", in, got)
		}
	}
}

// TestValidateTranscodeMinVMAF tests a minimum VMAF is a score from 0 to 100, saved without trailing zeros.
func TestValidateTranscodeMinVMAF(t *testing.T) {
	for in, want := range map[string]string{"": "", " ": "", "95": "95", " 93.50 ": "93.5", "0": "0", "100": "100"} {
		if got, err := ValidateTranscodeMinVMAF(in); err != nil || got != want {
			t.Errorf("ValidateTranscodeMinVMAF(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"100.1", "-1", "abc", "NaN", "Inf", "95%"} {
		if got, err := ValidateTranscodeMinVMAF(in); err == nil {
			t.Errorf("ValidateTranscodeMinVMAF(%q) = %q, want an error", in, got)
		}
	}
}

func TestValidateConcurrencyLimit(t *testing.T) {
	if ValidateConcurrencyLimit(0) != 1 {
		t.Errorf("expected 1")
	}
	if ValidateConcurrencyLimit(5) != 5 {
		t.Errorf("expected 5")
	}
}

func TestValidateMinFreeMem(t *testing.T) {
	tests := []struct {
		in     string
		expect string
		ok     bool
	}{
		{"2G", "2G", true},
		{"500M", "500M", true},
		{"200K", "200K", true},
		{"2000", "2000", true},
		{"x1", "", false},
		{"-5G", "", false},
		{"-2000", "", false},
		{"+1K", "", false},
	}

	for _, tt := range tests {
		out, err := ValidateMinFreeMem(tt.in)
		if tt.ok && err != nil {
			t.Errorf("unexpected error for %q", tt.in)
		}
		if !tt.ok && err == nil {
			t.Errorf("expected error for %q", tt.in)
		}
		if out != tt.expect {
			t.Errorf("expected %q got %q", tt.expect, out)
		}
	}
}

func TestValidateMaxCPU(t *testing.T) {
	// Zero values.
	if ValidateMaxCPU(0.0, false) != 101.0 {
		t.Errorf("expected 101")
	}
	if ValidateMaxCPU(0, true) != 0.0 {
		t.Errorf("expected passthrough")
	}

	// Non-zero values.
	if ValidateMaxCPU(100.0, false) != 101.0 {
		t.Errorf("expected 101")
	}
	if ValidateMaxCPU(10.0, false) != 10.0 {
		t.Errorf("expected passthrough")
	}
	if ValidateMaxCPU(2.0, false) != 5.0 {
		t.Errorf("expected clamp to 5")
	}
}
