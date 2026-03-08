package frame

import "sync"

// Pool provides recycling of frame pixel buffers to reduce GC pressure
// during recording.
type Pool struct {
	pool sync.Pool
}

// NewPool creates a frame buffer pool. bufSize is the expected buffer size
// (width * height * bytesPerPixel).
func NewPool(bufSize int) *Pool {
	return &Pool{
		pool: sync.Pool{
			New: func() any {
				buf := make([]byte, bufSize)
				return &buf
			},
		},
	}
}

// Get retrieves a buffer from the pool. The returned buffer may be larger
// than needed; use only the first `size` bytes.
func (p *Pool) Get(size int) []byte {
	bufPtr := p.pool.Get().(*[]byte)
	buf := *bufPtr
	if cap(buf) < size {
		buf = make([]byte, size)
	}
	return buf[:size]
}

// Put returns a buffer to the pool for reuse.
func (p *Pool) Put(buf []byte) {
	p.pool.Put(&buf)
}
