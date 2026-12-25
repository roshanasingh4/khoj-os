package main

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
)

// ReadWAV returns the PCM data of a 16-bit mono 16 kHz WAV file.
func ReadWAV(b []byte) ([]byte, error) {
	if len(b) < 12 || string(b[0:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return nil, errors.New("not a WAV file")
	}
	var fmtOK bool
	for p := 12; p+8 <= len(b); {
		id, size := string(b[p:p+4]), int(binary.LittleEndian.Uint32(b[p+4:p+8]))
		body := p + 8
		if body+size > len(b) {
			size = len(b) - body
		}
		switch id {
		case "fmt ":
			if size < 16 {
				return nil, errors.New("bad fmt chunk")
			}
			format := binary.LittleEndian.Uint16(b[body:])
			ch := binary.LittleEndian.Uint16(b[body+2:])
			rate := binary.LittleEndian.Uint32(b[body+4:])
			bits := binary.LittleEndian.Uint16(b[body+14:])
			if format != 1 || ch != 1 || rate != SampleRate || bits != 16 {
				return nil, fmt.Errorf("need 16-bit mono PCM at %d Hz (got format %d, %d channels, %d Hz, %d bits)", SampleRate, format, ch, rate, bits)
			}
			fmtOK = true
		case "data":
			if !fmtOK {
				return nil, errors.New("data before fmt")
			}
			return b[body : body+size&^1], nil
		}
		p = body + size + size%2
	}
	return nil, errors.New("no data chunk")
}

func cpuTime() time.Duration {
	var ru syscall.Rusage
	if syscall.Getrusage(syscall.RUSAGE_SELF, &ru) != nil {
		return 0
	}
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

func maxRSSMiB() float64 {
	var ru syscall.Rusage
	if syscall.Getrusage(syscall.RUSAGE_SELF, &ru) != nil {
		return 0
	}
	return float64(ru.Maxrss) / 1024 // KiB on Linux
}

// EvalResult is one reading, recognised as the app would: audio in pieces, live marks, then the end.
type EvalResult struct {
	Lang         string   `json:"lang"`
	Level        string   `json:"level"`
	Engine       string   `json:"engine"`
	Tokens       []string `json:"tokens"`
	OOV          []string `json:"oov"`
	Heard        string   `json:"heard"`
	Marks        string   `json:"marks"`
	Summary      Summary  `json:"summary"`
	LoadSeconds  float64  `json:"load_seconds"`
	AudioSeconds float64  `json:"audio_seconds"`
	WallSeconds  float64  `json:"wall_seconds"`
	CPUSeconds   float64  `json:"cpu_seconds"`
	RTF          float64  `json:"rtf"`     // wall time / audio time (below 1 is faster than speech)
	CPURTF       float64  `json:"cpu_rtf"` // CPU time / audio time, all threads
	ChunkMsMax   float64  `json:"chunk_ms_max"`
	ChunkMsP95   float64  `json:"chunk_ms_p95"`
	MaxRSSMiB    float64  `json:"max_rss_mib"`
	// FirstMark is how long after a word ends in the audio the page first shows it read (seconds of audio).
	LagSeconds float64 `json:"lag_seconds"`
}

func evalCmd(args []string) error {
	fs := flag.NewFlagSet("eval", flag.ExitOnError)
	models := fs.String("models", "/usr/share/khoj-os/apps/reading-coach/models", "models folder")
	lang := fs.String("lang", "en", "language")
	level := fs.String("level", "story", "level (letters, words, sentences, paragraph, story)")
	text := fs.String("text", "", "the page")
	textFile := fs.String("text-file", "", "the page, from a file")
	wav := fs.String("wav", "", "the reading: 16-bit mono 16 kHz WAV")
	chunk := fs.Float64("chunk", 0.25, "seconds of audio per piece (the page sends 0.25 s)")
	realtime := fs.Bool("realtime", false, "feed the audio at the speed of speech (for CPU use under load)")
	hyp := fs.String("hyp", "", "instead of a model: align this transcript (for comparing other recognisers)")
	fs.Parse(args)

	page := *text
	if *textFile != "" {
		b, err := os.ReadFile(*textFile)
		if err != nil {
			return err
		}
		page = string(b)
	}
	tokens := Tokenize(page)
	if len(tokens) == 0 {
		return errors.New("no words in the text")
	}
	res := EvalResult{Lang: *lang, Level: *level, OOV: []string{}}
	for _, t := range tokens {
		res.Tokens = append(res.Tokens, t.Show)
	}
	var pcm []byte
	if *wav != "" {
		b, err := os.ReadFile(*wav)
		if err != nil {
			return err
		}
		if pcm, err = ReadWAV(b); err != nil {
			return fmt.Errorf("%s: %w", *wav, err)
		}
		res.AudioSeconds = float64(len(pcm)) / 2 / SampleRate
	}

	var heard []Heard
	if *hyp != "" {
		res.Engine = "transcript"
		for _, w := range strings.Fields(*hyp) {
			if k := keyOf(w); k != "" {
				heard = append(heard, Heard{Word: k})
			}
		}
	} else {
		if pcm == nil {
			return errors.New("-wav is needed")
		}
		eng, err := newVoskEngine(*models)
		if err != nil {
			return err
		}
		res.Engine = eng.Name()
		t0 := time.Now()
		grammar, err := eng.Prepare(*lang, tokens, *level == "letters")
		if err != nil {
			return fmt.Errorf("%s: %w", *lang, err)
		}
		rec, err := eng.New(*lang, grammar)
		if err != nil {
			return err
		}
		res.LoadSeconds = time.Since(t0).Seconds()
		for _, t := range tokens {
			if t.OOV {
				res.OOV = append(res.OOV, t.Show)
			}
		}
		step := int(*chunk*SampleRate) * 2
		var lat []float64
		c0, w0 := cpuTime(), time.Now()
		readAt := make([]float64, len(tokens)) // audio time when each word was first shown read
		for p := 0; p < len(pcm); p += step {
			q := min(p+step, len(pcm))
			if *realtime {
				time.Sleep(time.Until(w0.Add(time.Duration(float64(q) / 2 / SampleRate * float64(time.Second)))))
			}
			t := time.Now()
			if err := rec.Accept(pcm[p:q]); err != nil {
				return err
			}
			a := Align(tokens, rec.Heard(), false)
			lat = append(lat, float64(time.Since(t).Microseconds())/1000)
			for i := 0; i < a.Current; i++ {
				if readAt[i] == 0 {
					readAt[i] = float64(q) / 2 / SampleRate
				}
			}
		}
		heard = rec.Finish()
		rec.Close()
		res.WallSeconds = time.Since(w0).Seconds()
		res.CPUSeconds = (cpuTime() - c0).Seconds()
		if res.AudioSeconds > 0 {
			res.RTF = res.WallSeconds / res.AudioSeconds
			res.CPURTF = res.CPUSeconds / res.AudioSeconds
		}
		sort.Float64s(lat)
		if len(lat) > 0 {
			res.ChunkMsMax = lat[len(lat)-1]
			res.ChunkMsP95 = lat[(len(lat)*95)/100]
		}
		// Lag: how long after the end of each word (in the final timing) it was shown as read, averaged.
		fin := Align(tokens, heard, true)
		var sum float64
		var n int
		for i, j := range fin.HeardAt {
			if j >= 0 && readAt[i] > 0 && heard[j].End > 0 {
				sum += max(0, readAt[i]-heard[j].End)
				n++
			}
		}
		if n > 0 {
			res.LagSeconds = sum / float64(n)
		}
		res.MaxRSSMiB = maxRSSMiB()
	}
	fin := Align(tokens, heard, true)
	res.Marks = string(fin.Marks)
	res.Summary = Summarise(tokens, heard, fin, res.AudioSeconds)
	var hw []string
	for _, h := range heard {
		hw = append(hw, h.Word)
	}
	res.Heard = strings.Join(hw, " ")
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	return enc.Encode(res)
}

// coverageCmd reports, for each content item of a language, the words its model cannot hear.
func coverageCmd(args []string) error {
	fs := flag.NewFlagSet("coverage", flag.ExitOnError)
	models := fs.String("models", "/usr/share/khoj-os/apps/reading-coach/models", "models folder")
	content := fs.String("content", "/usr/share/khoj-os/apps/reading-coach/content", "content folder")
	lang := fs.String("lang", "en", "language")
	fs.Parse(args)
	eng, err := newVoskEngine(*models)
	if err != nil {
		return err
	}
	if !eng.Has(*lang) {
		return fmt.Errorf("no model for %s", *lang)
	}
	files, _ := filepath.Glob(filepath.Join(*content, *lang, "*.json"))
	sort.Strings(files)
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		var item struct {
			ID    string `json:"id"`
			Level string `json:"level"`
			Pages []struct {
				Text string `json:"text"`
			} `json:"pages"`
		}
		if err := json.Unmarshal(b, &item); err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
		words, oov := 0, []string{}
		for _, p := range item.Pages {
			tokens := Tokenize(p.Text)
			if _, err := eng.Prepare(*lang, tokens, item.Level == "letters"); err != nil {
				return err
			}
			for _, t := range tokens {
				words++
				if t.OOV {
					oov = append(oov, t.Show)
				}
			}
		}
		_ = enc.Encode(map[string]any{"id": item.ID, "level": item.Level, "words": words, "oov": len(oov), "oov_words": oov})
	}
	return nil
}
