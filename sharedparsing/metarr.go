package sharedparsing

import (
	"strconv"
	"strings"

	"github.com/TubarrApp/gocommon/sharedconsts"
	"github.com/TubarrApp/gocommon/sharedmodels"
)

// ParseMetarrProgress reads a Metarr progress line, as written by sharedmodels.MetarrProgress's Line.
func ParseMetarrProgress(line string) (p sharedmodels.MetarrProgress, ok bool) {
	rest, ok := strings.CutPrefix(line, sharedconsts.MetarrStdoutProgress)
	if !ok {
		return p, false
	}
	p.Percent, p.ETA = -1, -1
	for field := range strings.FieldsSeq(rest) {
		key, val, _ := strings.Cut(field, "=")
		switch key {
		case "pct":
			if f, err := strconv.ParseFloat(val, 64); err == nil {
				p.Percent = f
			}
		case "frame":
			p.Frame, _ = strconv.ParseInt(val, 10, 64)
		case "fps":
			p.FPS, _ = strconv.ParseFloat(val, 64)
		case "speed":
			p.Speed = val
		case "eta":
			if n, err := strconv.ParseInt(val, 10, 64); err == nil {
				p.ETA = n
			}
		case "pass":
			p.Pass, _ = strconv.Atoi(val)
		case "passes":
			p.Passes, _ = strconv.Atoi(val)
		}
	}
	return p, true
}
