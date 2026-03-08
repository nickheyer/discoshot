package encode

import (
	"log"
	"sync"

	"github.com/nickheyer/discoshot/pkg/frame"
)

// Pipeline manages buffered frame encoding with a drop strategy.
type Pipeline struct {
	mu       sync.Mutex
	encoder  VideoEncoder
	frames   chan *frame.Frame
	done     chan struct{}
	dropped  int
	encoded  int
	running  bool
}

// NewPipeline creates a frame encoding pipeline.
// bufSize controls how many frames are buffered before dropping.
func NewPipeline(encoder VideoEncoder, bufSize int) *Pipeline {
	return &Pipeline{
		encoder: encoder,
		frames:  make(chan *frame.Frame, bufSize),
		done:    make(chan struct{}),
	}
}

// Start begins consuming frames from the input channel and encoding them.
func (p *Pipeline) Start(input <-chan *frame.Frame) {
	p.mu.Lock()
	p.running = true
	p.mu.Unlock()

	go func() {
		defer close(p.done)
		for f := range input {
			select {
			case p.frames <- f:
			default:
				// Drop oldest frame
				select {
				case <-p.frames:
					p.mu.Lock()
					p.dropped++
					p.mu.Unlock()
				default:
				}
				p.frames <- f
			}
		}
	}()

	go func() {
		for f := range p.frames {
			if err := p.encoder.WriteFrame(f); err != nil {
				log.Printf("encode: frame error: %v", err)
				continue
			}
			p.mu.Lock()
			p.encoded++
			p.mu.Unlock()
		}
	}()
}

// Stop signals the pipeline to finish.
func (p *Pipeline) Stop() {
	p.mu.Lock()
	p.running = false
	p.mu.Unlock()
	close(p.frames)
}

// Stats returns encoding statistics.
func (p *Pipeline) Stats() (encoded, dropped int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.encoded, p.dropped
}
