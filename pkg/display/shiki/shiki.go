// Package shiki optionally prepares Shiki highlights for native CodeBlocks.
// It starts a local Node worker only when an application explicitly opens it.
package shiki

import (
	"context"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
)

//go:embed worker.mjs
var worker string

// Highlights contains both palettes for one source snapshot. Unknown
// languages and ANSI return a zero Highlights value for native fallback.
type Highlights struct {
	Light, Dark *display.CodeBlockHighlights
}

type Options struct {
	// ProjectDir contains the local Shiki 3.23.0 installation.
	ProjectDir string
	// Node defaults to "node" on PATH.
	Node string
}

// Client reuses one worker and its loaded grammars. It can serve concurrent
// callers. The context passed to Open owns the worker's lifetime.
type Client struct {
	cancel  context.CancelFunc
	done    chan struct{}
	jobs    chan job
	failure error
}

type request struct {
	Source   string `json:"source"`
	Language string `json:"language"`
}

type job struct {
	ctx     context.Context
	input   request
	results chan response
}

type response struct {
	Error       string  `json:"error"`
	Unsupported bool    `json:"unsupported"`
	Tokens      []token `json:"tokens"`
}

type token struct {
	Start, End  int
	Light, Dark ink
}

type ink struct {
	Foreground, Background string
	Bold, Italic           bool
}

// Open starts a worker and verifies its locally installed dependencies.
// Startup can block. Call it outside the UI thread.
func Open(ctx context.Context, options Options) (*Client, error) {
	ctx, cancel := context.WithCancel(ctx)
	node := options.Node
	if node == "" {
		node = "node"
	}
	cmd := exec.CommandContext(ctx, node, "--input-type=module", "--eval", worker)
	cmd.Dir = options.ProjectDir
	write, err := cmd.StdinPipe()
	if err != nil {
		cancel()
		return nil, fmt.Errorf("shiki input: %w", err)
	}
	read, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		write.Close()
		return nil, fmt.Errorf("shiki output: %w", err)
	}
	if err := cmd.Start(); err != nil {
		cancel()
		return nil, fmt.Errorf("start shiki worker: %w", err)
	}
	decoder := json.NewDecoder(read)
	var ready response
	err = decoder.Decode(&ready)
	if err != nil || ready.Error != "" || ctx.Err() != nil {
		cause := ctx.Err()
		cancel()
		_ = cmd.Wait()
		if cause != nil {
			return nil, cause
		}
		if ready.Error != "" {
			err = errors.New(ready.Error)
		}
		return nil, fmt.Errorf("initialize shiki worker: %w", err)
	}
	client := &Client{cancel: cancel, done: make(chan struct{}), jobs: make(chan job)}
	go client.run(ctx, cmd, json.NewEncoder(write), decoder)
	return client, nil
}

// Close stops the worker and releases its process. It is safe to call again.
func (c *Client) Close() {
	c.cancel()
	<-c.done
}

// Highlight prepares styles without changing the source. Call it outside the
// UI thread, then publish the result through the window's Update method.
// A canceled request returns promptly. If already sent, its reply is drained
// before processing more jobs, so the worker remains available.
func (c *Client) Highlight(ctx context.Context, source, language string) (Highlights, error) {
	if err := ctx.Err(); err != nil {
		return Highlights{}, err
	}
	if !utf8.ValidString(source) {
		return Highlights{}, errors.New("shiki source must be valid UTF-8")
	}
	results := make(chan response, 1)
	select {
	case <-ctx.Done():
		return Highlights{}, ctx.Err()
	case <-c.done:
		return Highlights{}, c.failure
	case c.jobs <- job{ctx: ctx, input: request{Source: source, Language: language}, results: results}:
	}
	select {
	case <-ctx.Done():
		return Highlights{}, ctx.Err()
	case <-c.done:
		return Highlights{}, c.failure
	case reply := <-results:
		return reply.highlights(source)
	}
}

func (c *Client) run(ctx context.Context, cmd *exec.Cmd, encoder *json.Encoder, decoder *json.Decoder) {
	defer func() {
		c.cancel()
		_ = cmd.Wait()
		close(c.done)
	}()
	for {
		select {
		case <-ctx.Done():
			c.failure = ctx.Err()
			return
		case job := <-c.jobs:
			if job.ctx.Err() != nil {
				continue
			}
			var reply response
			err := encoder.Encode(job.input)
			if err == nil {
				err = decoder.Decode(&reply)
			}
			if err == nil {
				job.results <- reply
				continue
			}
			c.failure = ctx.Err()
			if c.failure == nil {
				c.failure = fmt.Errorf("shiki worker: %w", err)
			}
			return
		}
	}
}

func (r response) highlights(source string) (Highlights, error) {
	if r.Error != "" {
		return Highlights{}, errors.New(r.Error)
	}
	if r.Unsupported {
		return Highlights{}, nil
	}
	light := make([]display.CodeBlockHighlightSpan, len(r.Tokens))
	dark := make([]display.CodeBlockHighlightSpan, len(r.Tokens))
	for i, token := range r.Tokens {
		var err error
		light[i], err = token.Light.span(token.Start, token.End)
		if err != nil {
			return Highlights{}, err
		}
		dark[i], err = token.Dark.span(token.Start, token.End)
		if err != nil {
			return Highlights{}, err
		}
	}
	lightPalette, err := display.NewCodeBlockHighlights(source, light)
	if err != nil {
		return Highlights{}, err
	}
	darkPalette, err := display.NewCodeBlockHighlights(source, dark)
	if err != nil {
		return Highlights{}, err
	}
	return Highlights{Light: lightPalette, Dark: darkPalette}, nil
}

func (s ink) span(start, end int) (display.CodeBlockHighlightSpan, error) {
	fg, err := tokenColor(s.Foreground)
	if err != nil {
		return display.CodeBlockHighlightSpan{}, err
	}
	bg, err := tokenColor(s.Background)
	if err != nil {
		return display.CodeBlockHighlightSpan{}, err
	}
	return display.CodeBlockHighlightSpan{Start: start, End: end,
		Foreground: fg, Background: bg, Bold: s.Bold, Italic: s.Italic}, nil
}

func tokenColor(value string) (style.Color, error) {
	if value == "" {
		return style.Color{}, nil
	}
	if (len(value) != 7 && len(value) != 9) || value[0] != '#' {
		return style.Color{}, fmt.Errorf("invalid shiki color %q", value)
	}
	color := [4]byte{0, 0, 0, 255}
	if _, err := hex.Decode(color[:], []byte(value[1:])); err != nil {
		return style.Color{}, fmt.Errorf("invalid shiki color %q: %w", value, err)
	}
	return style.RGBA(color[0], color[1], color[2], float32(color[3])/255), nil
}
