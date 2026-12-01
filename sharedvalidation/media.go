package sharedvalidation

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/TubarrApp/gocommon/sharedconsts"
)

// ValidateMaxResolution returns a maximum resolution's shorter side in pixels, e.g. "1080" from "1080p" or "2160" from "4k".
func ValidateMaxResolution(r string) (string, error) {
	// Normalize string.
	r = strings.ToLower(r)
	r = strings.ReplaceAll(r, " ", "")
	r = strings.TrimSuffix(r, "p")
	r = strings.TrimSuffix(r, "i")

	// Check blank.
	if r == "" {
		return "", nil
	}

	// Grab value from alias mapping, e.g. "4k" -> "2160".
	if pixels, ok := sharedconsts.ResolutionAlias[r]; ok {
		return pixels, nil
	}

	// Get pixel width.
	pixels, err := strconv.Atoi(r)
	if err != nil || pixels <= 0 {
		return "", fmt.Errorf("max resolution should be a size like 1080, 1080p, 4k or 8k, got %q", r)
	}
	return strconv.Itoa(pixels), nil
}

// ValidateTranscodeQuality validates a quality for a target codec, clamped to its encoder's range (0-63 for AV1 and VP9, 4-63 for VP8, otherwise 0-51).
func ValidateTranscodeQuality(codec, q string) (string, error) {
	if q == "" {
		return "", nil
	}
	if codec == sharedconsts.VCodecMPEG2 {
		return "", fmt.Errorf("mpeg2 has no quality setting, remove its -crf")
	}

	// Normalize input.
	q = strings.ReplaceAll(q, " ", "")

	// Validate integer.
	qNum, err := strconv.ParseInt(q, 10, 64)
	if err != nil {
		return "", fmt.Errorf("transcode quality should be a whole number, got %q", q)
	}

	// Clamp to valid range.
	var upperVal int64 = 51 // H.264 and HEVC.
	if codec == sharedconsts.VCodecAV1 ||
		codec == sharedconsts.VCodecVP8 ||
		codec == sharedconsts.VCodecVP9 {
		upperVal = 63
	}
	var lowerVal int64
	if codec == sharedconsts.VCodecVP8 {
		lowerVal = 4 // The VP8 encoder won't start below its default lowest quantizer.
	}
	qNum = min(max(qNum, lowerVal), upperVal)

	return strconv.FormatInt(qNum, 10), nil
}

// ValidateTranscodeMinSaving returns a minimum saving as a whole percent from 0 to 99, e.g. "25" from "25%", blank for none.
func ValidateTranscodeMinSaving(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	n, err := strconv.Atoi(strings.TrimSpace(strings.TrimSuffix(s, "%")))
	if err != nil || n < 0 || n > 99 {
		return "", fmt.Errorf("minimum saving should be a whole percent from 0 to 99, got %q", s)
	}
	return strconv.Itoa(n), nil
}

// ValidateTranscodeMinVMAF returns a minimum VMAF score from 0 to 100, e.g. "93.5", blank for none.
func ValidateTranscodeMinVMAF(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	score, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(score) || score < 0 || score > 100 {
		return "", fmt.Errorf("minimum VMAF should be a score from 0 to 100, got %q", s)
	}
	return strconv.FormatFloat(score, 'f', -1, 64), nil
}
