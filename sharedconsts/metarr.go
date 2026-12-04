package sharedconsts

// Metarr flags Tubarr passes, without the leading "--".
const (
	// Main program elements.
	MetarrFlagDebug       = "debug"
	MetarrFlagMaxCPU      = "max-cpu"
	MetarrFlagMinFreeMem  = "min-free-mem"
	MetarrFlagRenameStyle = "rename-style"

	// File operations.
	MetarrFlagOutputExt          = "output-ext"
	MetarrFlagFilenameOps        = "filename-ops"
	MetarrFlagPurgeOriginalVideo = "purge-original-video"
	MetarrFlagOutputDirectory    = "output-directory"

	// Metadata operations.
	MetarrFlagMetaOps       = "meta-ops"
	MetarrFlagMetaOverwrite = "meta-overwrite"
	MetarrFlagWriteNFO      = "write-nfo"

	// Video and metadata files.
	MetarrFlagMetaFile  = "meta-file"
	MetarrFlagVideoFile = "video-file"

	// FFmpeg.
	MetarrFlagExtraFFmpegArgs            = "extra-ffmpeg-args"
	MetarrFlagStripThumbnail             = "strip-thumbnail"
	MetarrFlagThumbnail                  = "thumbnail"
	MetarrFlagTranscodeGPU               = "transcode-gpu"
	MetarrFlagTranscodeGPUNode           = "transcode-gpu-node"
	MetarrFlagTranscodeVideoCodecs       = "transcode-video-codecs"
	MetarrFlagTranscodeAudioCodecs       = "transcode-audio-codecs"
	MetarrFlagTranscodeVideoArgs         = "transcode-video-args"
	MetarrFlagTranscodeAudioArgs         = "transcode-audio-args"
	MetarrFlagVideoCompressionThresholds = "video-compression-thresholds"
	MetarrFlagAudioCompressionThresholds = "audio-compression-thresholds"
	MetarrFlagTranscodeMinSaving         = "transcode-min-saving"
	MetarrFlagTranscodeMinVMAF           = "transcode-min-vmaf"
	MetarrFlagTranscodeMinAvgVMAF        = "transcode-min-avg-vmaf"
)

// Starts of the lines Metarr prints on stdout for the program running it (e.g. Tubarr).
const (
	MetarrStdoutCurrentVideoPath = "current video path: " // Printed each time the video's path changes on disk.
	MetarrStdoutFinalVideoPath   = "final video path: "
	MetarrStdoutFinalJSONPath    = "final json path: " // Empty once the metafile is purged or gone.
	MetarrStdoutError            = "metarr error: "
	MetarrStdoutProgress         = "metarr progress: " // Followed by sharedmodels.MetarrProgress's fields.
)

// Metarr's directory in the user's home directory, and its log file there.
const (
	MetarrHomeDir = ".metarr"
	MetarrLogFile = "metarr.log"
)
