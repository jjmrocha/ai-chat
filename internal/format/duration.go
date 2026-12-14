package format

import (
	"strconv"
	"time"
)

func Duration(d time.Duration) string {
	switch {
	case d >= time.Second:
		return d.Truncate(time.Second).String()
	case d >= time.Millisecond:
		return strconv.FormatInt(d.Milliseconds(), 10) + "ms"
	default:
		return "<1ms"
	}
}
