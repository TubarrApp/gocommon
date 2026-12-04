package sharedmodels

import (
	"fmt"

	"github.com/TubarrApp/gocommon/sharedconsts"
)

// MetarrProgress is a running Metarr transcode's latest FFmpeg progress.
type MetarrProgress struct {
	Percent float64 `json:"percent"` // -1 when the video's duration is unknown.
	Frame   int64   `json:"frame"`
	FPS     float64 `json:"fps"`
	Speed   string  `json:"speed"`
	ETA     int64   `json:"eta"` // Seconds left, -1 when unknown.
	Pass    int     `json:"pass"`
	Passes  int     `json:"passes"`
}

// Line returns the progress as the line Metarr prints on stdout, e.g.
// "metarr progress: pct=25.0 frame=120 fps=30.0 speed=1.52x eta=40 pass=1 passes=2".
func (p MetarrProgress) Line() string {
	return fmt.Sprintf("%spct=%.1f frame=%d fps=%.1f speed=%s eta=%d pass=%d passes=%d",
		sharedconsts.MetarrStdoutProgress, p.Percent, p.Frame, p.FPS, p.Speed, p.ETA, p.Pass, p.Passes)
}
