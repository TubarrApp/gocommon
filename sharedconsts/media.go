package sharedconsts

// Simple string type for media forms, used in sharedvalidation/containers.go (etc.)
// to distinguish between video and audio.
type MediaType string

const (
	Video MediaType = "video"
	Audio MediaType = "audio"
)

// Compression thresholds.
const (
	BPPPFHighCompressionThreshold        = 0.04
	BPPPFMediumCompressionThreshold      = 0.08
	AudioBPSPCHighCompressionThreshold   = 64000
	AudioBPSPCMediumCompressionThreshold = 128000
	TranscodeMinSaving                   = 20 // Percent a "?" codec entry's samples must shrink by.
)

// CompressionLevel defines the compression levels for a file.
type CompressionLevel string

const (
	CompressionBlank  CompressionLevel = ""
	CompressionLow    CompressionLevel = "lc"
	CompressionMedium CompressionLevel = "mc"
	CompressionHigh   CompressionLevel = "hc"
)

// ResolutionAlias maps resolution names to their shorter side in pixels.
var ResolutionAlias = map[string]string{
	"4k": "2160",
	"8k": "4320",
}

// VideoResolutions lists the resolution tiers by the shorter side, smallest first. A video is in the largest tier it reaches.
var VideoResolutions = []int{144, 240, 360, 480, 720, 1080, 1440, 2160, 4320}

// ValidCompressionLevels maps valid compression levels.
var ValidCompressionLevels = map[string]CompressionLevel{
	string(CompressionBlank):  CompressionBlank,
	string(CompressionLow):    CompressionLow,
	string(CompressionMedium): CompressionMedium,
	string(CompressionHigh):   CompressionHigh,
}

// ValidVideoCodecs maps valid video codec names.
var ValidVideoCodecs = map[string]struct{}{
	VCodecCopy:  {},
	VCodecAV1:   {},
	VCodecH264:  {},
	VCodecHEVC:  {},
	VCodecMPEG2: {},
	VCodecVP8:   {},
	VCodecVP9:   {},
}

// VideoCodecMaxPasses maps video codecs to the most encoding passes their encoder uses.
var VideoCodecMaxPasses = map[string]int{
	VCodecAV1:   2,
	VCodecH264:  3,
	VCodecHEVC:  3,
	VCodecMPEG2: 3,
	VCodecVP8:   2,
	VCodecVP9:   2,
}

// MultiPassNeedsBitrate holds video codecs whose encoder needs a target bitrate, not a quality, for more than one pass.
var MultiPassNeedsBitrate = map[string]struct{}{
	VCodecAV1:   {},
	VCodecH264:  {},
	VCodecHEVC:  {},
	VCodecMPEG2: {},
}

// QualityOrBitrate holds video codecs whose encoder takes a quality or a target bitrate, not both: AV1's won't start, H.264's and HEVC's ignore the bitrate.
var QualityOrBitrate = map[string]struct{}{
	VCodecAV1:  {},
	VCodecH264: {},
	VCodecHEVC: {},
}

// ValidAudioCodecs maps valid audio codec names.
var ValidAudioCodecs = map[string]struct{}{
	ACodecCopy:   {},
	ACodecAAC:    {},
	ACodecAC3:    {},
	ACodecALAC:   {},
	ACodecDTS:    {},
	ACodecEAC3:   {},
	ACodecFLAC:   {},
	ACodecMP2:    {},
	ACodecMP3:    {},
	ACodecOpus:   {},
	ACodecPCM:    {},
	ACodecTrueHD: {},
	ACodecVorbis: {},
	ACodecWAV:    {},
}
