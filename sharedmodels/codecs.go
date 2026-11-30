package sharedmodels

import "github.com/TubarrApp/gocommon/sharedconsts"

// FromCodec holds information about the 'from' codec.
// e.g. lc_h264 (h264 with low compression).
type FromCodec struct {
	Codec       string
	Compression sharedconsts.CompressionLevel
	Resolution  int // Resolution tier by the shorter side, e.g. 1080, 0 for any.
}

// ToCodec holds a codec entry's target, e.g. av1 from "h264:av1?".
type ToCodec struct {
	Codec     string
	IfSmaller bool // From a "?" after the codec: encode only if samples show it saves enough space.
}

// EncoderArgs holds a target codec's encoder args, with the ones Metarr converts for GPU encoders taken out.
type EncoderArgs struct {
	Quality     string   // From -crf.
	PixFmt      string   // From -pix_fmt.
	VideoFilter string   // From -vf or -filter:v.
	Passes      int      // From -pass, 0 for one pass.
	Bitrate     string   // From -b:v, in bits per second, blank for none.
	Args        []string // The rest, as typed.
}

// CompressionThresholds holds the bitrates, in bits per second, below which a stream has high or medium compression, 0 for
// one not given.
type CompressionThresholds struct {
	HighBelow   int64 // From hc<.
	MediumBelow int64 // From mc< or lc>. From it up is low compression.
}

// AudioEncoderArgs holds a target audio codec's encoder args, with -af, -ac and -ar taken out as typed for Metarr to add itself.
type AudioEncoderArgs struct {
	Filter     string   // From -af or -filter:a.
	Channels   string   // From -ac.
	SampleRate string   // From -ar.
	Args       []string // The rest, as typed.
}

// EncoderSettings holds the settings encoder args are judged with, as a video will get them.
type EncoderSettings struct {
	VideoArgs   []string // "codec:args" lines.
	AudioArgs   []string // "codec:args" lines for audio.
	VideoCodecs []string // Video codec entries.
	AudioCodecs []string // Audio codec entries.
	ExtraArgs   string   // Extra FFmpeg args.
	OutputExt   string   // Blank or "same" keeps the video's container.
	Software    bool     // Whether software encoders run, as GPU encoders take other values.
}

// NewFromCodec returns a 'FromCodec' model.
func NewFromCodec(codec string, compression sharedconsts.CompressionLevel) FromCodec {
	return FromCodec{
		Codec:       codec,
		Compression: compression,
	}
}
