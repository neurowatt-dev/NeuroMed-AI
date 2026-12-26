package install

import (
	"io"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/pardnchiu/go-pkg/utils/msg"
)

const (
	STEP_DOWNLOAD = "download"
	STEP_INSTALL  = "install"
	STEP_CONNECT  = "connect"

	MAX_LINES = 8
)

var ErrBusy = msg.New(msg.Conflict, "extension", "another enable or disable is in progress")

type State struct {
	Supported bool     `json:"supported"`
	Enabled   bool     `json:"enabled"`
	Busy      bool     `json:"busy"`
	Step      string   `json:"step,omitempty"`
	Detail    string   `json:"detail,omitempty"`
	Lines     []string `json:"lines"`
	Elapsed   int      `json:"elapsed"`
	Error     string   `json:"error,omitempty"`
	Grant     string   `json:"grant_command,omitempty"`
}

type Progress struct {
	mu      sync.Mutex
	busy    bool
	step    string
	detail  string
	lines   []string
	started time.Time
	ended   time.Time
	err     string
}

func (p *Progress) Begin() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.busy {
		return false
	}
	p.busy, p.step, p.detail, p.lines, p.err = true, "", "", nil, ""
	p.started, p.ended = time.Now(), time.Time{}
	return true
}

func (p *Progress) End(err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.busy, p.ended = false, time.Now()
	if err != nil {
		p.err = err.Error()
	}
}

func (p *Progress) SetStep(step, detail string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.step, p.detail = step, detail
}

func (p *Progress) Add(text string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for line := range strings.SplitSeq(text, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			p.lines = append(p.lines, line)
		}
	}
	p.lines = slices.Clone(p.lines[max(len(p.lines)-MAX_LINES, 0):])
}

func (p *Progress) Fill(state State) State {
	p.mu.Lock()
	defer p.mu.Unlock()
	state.Busy, state.Step, state.Detail, state.Error = p.busy, p.step, p.detail, p.err
	state.Lines = append([]string{}, p.lines...)
	switch {
	case p.busy:
		state.Elapsed = int(time.Since(p.started).Seconds())
	case !p.ended.IsZero():
		state.Elapsed = int(p.ended.Sub(p.started).Seconds())
	}
	return state
}

type lineWriter struct {
	rest string
	each func(string)
}

func LineWriter(each func(string)) io.Writer {
	return &lineWriter{each: each}
}

func (w *lineWriter) Write(raw []byte) (int, error) {
	w.rest += string(raw)
	for {
		line, rest, ok := strings.Cut(w.rest, "\n")
		if !ok {
			return len(raw), nil
		}
		w.rest = rest
		w.each(line)
	}
}
