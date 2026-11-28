package datedemo

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/dop251/goja"
)

//go:embed chrono/bundle.js.gz
var chronoBundle []byte

//go:embed chrono/local-date.js
var chronoLocalDate string

// Date's TimeClip limit, in milliseconds from the Unix epoch.
const maxDateMilliseconds = 8.64e15

var chronoEngine = sync.OnceValues(newChronoParser)
var chronoLock sync.Mutex

type chronoParser struct {
	runtime  *goja.Runtime
	parse    goja.Callable
	location *time.Location
}

func newChronoParser() (*chronoParser, error) {
	reader, err := gzip.NewReader(bytes.NewReader(chronoBundle))
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	source, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}
	program, err := goja.Compile("chrono-date.js", chronoLocalDate+"\n"+string(source), true)
	if err != nil {
		return nil, err
	}
	runtime := goja.New()
	p := &chronoParser{runtime: runtime, location: time.UTC}
	if err := runtime.Set("chronoOffset", p.offset); err != nil {
		return nil, err
	}
	if err := runtime.Set("chronoLocalEpoch", p.localEpoch); err != nil {
		return nil, err
	}
	if _, err := runtime.RunProgram(program); err != nil {
		return nil, err
	}
	parse, ok := goja.AssertFunction(runtime.Get("parseEnglishDate"))
	if !ok {
		return nil, errors.New("missing Chrono entry point")
	}
	p.parse = parse
	return p, nil
}

// Warm initializes the parser and its regular expressions before the first edit.
func Warm() error {
	_, err := Relative("tomorrow", time.Now())
	return err
}

// Relative parses with the fixed Chrono English grammar used by shadcn.
// The reference determines the parser's local time zone. The result is
// returned in that location, including when the text supplies an offset.
func Relative(text string, reference time.Time) (time.Time, error) {
	if strings.TrimSpace(text) == "" || reference.Before(time.UnixMilli(-maxDateMilliseconds)) || reference.After(time.UnixMilli(maxDateMilliseconds)) {
		return time.Time{}, errDate
	}
	p, err := chronoEngine()
	if err != nil {
		return time.Time{}, fmt.Errorf("start Chrono: %w", err)
	}
	chronoLock.Lock()
	defer chronoLock.Unlock()
	p.location = reference.Location()
	result, err := p.parse(goja.Undefined(), p.runtime.ToValue(text), p.runtime.ToValue(reference.UnixMilli()))
	if err != nil {
		return time.Time{}, fmt.Errorf("parse with Chrono: %w", err)
	}
	if goja.IsNull(result) || goja.IsUndefined(result) {
		return time.Time{}, errDate
	}
	value := result.ToFloat()
	if math.IsNaN(value) || math.Abs(value) > maxDateMilliseconds {
		return time.Time{}, errDate
	}
	return time.UnixMilli(int64(value)).In(reference.Location()), nil
}

func (p *chronoParser) offset(epoch float64) float64 {
	if math.IsNaN(epoch) || math.Abs(epoch) > maxDateMilliseconds {
		return math.NaN()
	}
	_, seconds := time.UnixMilli(int64(epoch)).In(p.location).Zone()
	return float64(seconds) * 1000
}

func (p *chronoParser) localEpoch(wallMillis float64) float64 {
	if math.IsNaN(wallMillis) || math.Abs(wallMillis) > maxDateMilliseconds || p.location == time.UTC {
		return wallMillis
	}
	wall := time.UnixMilli(int64(wallMillis))
	// Each candidate offset must be active at the resulting instant. Walk
	// the nearby periods in chronological order, so a repeated hour uses
	// the first occurrence. A skipped hour is interpreted with the old
	// offset, advancing by the gap as JavaScript Date does.
	const horizon = 36 * time.Hour
	period, limit := wall.Add(-horizon).In(p.location), wall.Add(horizon)
	for {
		_, offset := period.Zone()
		shift := time.Duration(offset) * time.Second
		candidate := wall.Add(-shift)
		_, end := period.ZoneBounds()
		if !candidate.Before(period) && (end.IsZero() || candidate.Before(end)) {
			return float64(candidate.UnixMilli())
		}
		if end.IsZero() || !end.After(period) || end.After(limit) {
			return math.NaN()
		}
		period = end.In(p.location)
		_, after := period.Zone()
		if !wall.Before(end.Add(shift)) && wall.Before(end.Add(time.Duration(after)*time.Second)) {
			return float64(candidate.UnixMilli())
		}
	}
}
