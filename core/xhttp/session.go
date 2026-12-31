package xhttp

import (
	"net"
	"time"
)

// The server mutex guards the pairing table, sequence window and byte budget.
// Never perform socket I/O under it. A POST may precede its GET.
type session struct {
	id                     string
	app, wire              net.Conn
	upload                 net.Conn
	done                   chan struct{}
	timer                  *time.Timer
	down, stream, draining bool
	pending                map[uint64][]byte
	next                   uint64
}

func (s *Server) getLocked(id string) *session {
	if q := s.sessions[id]; q != nil {
		return q
	}
	if s.closed || len(s.sessions) >= 8192 {
		return nil
	}
	app, wire := net.Pipe()
	q := &session{id: id, app: app, wire: wire, done: make(chan struct{})}
	s.sessions[id] = q
	q.timer = time.AfterFunc(30*time.Second, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if !q.down || (!q.stream && q.next == 0) {
			s.dropLocked(q)
		}
	})
	return q
}

func (s *Server) claim(id string, down, stream bool) *session {
	s.mu.Lock()
	defer s.mu.Unlock()
	q := s.getLocked(id)
	if q == nil || down && q.down || stream && (q.stream || q.pending != nil) {
		return nil
	}
	if down && stream {
		// stream-one has independent upload and download completion.
		reader, writer := net.Pipe()
		q.upload = writer
		q.app = &splitStream{Conn: q.app, reader: reader}
	}
	q.down = q.down || down
	q.stream = q.stream || stream
	if q.down && (q.stream || q.next > 0) {
		q.timer.Stop()
	}
	return q
}
func (s *Server) drop(q *session) { s.mu.Lock(); defer s.mu.Unlock(); s.dropLocked(q) }
func (s *Server) dropLocked(q *session) {
	if s.sessions[q.id] != q {
		return
	}
	delete(s.sessions, q.id)
	q.timer.Stop()
	close(q.done)
	for _, data := range q.pending {
		s.buffered -= len(data)
	}
	q.pending = nil
	if q.upload != nil {
		q.upload.Close()
	}
	q.wire.Close()
	q.app.Close()
}
func (s *Server) enqueue(id string, n uint64, data []byte) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	window := uint64(s.options.GetNormalizedScMaxBufferedPosts())
	if len(data) == 0 || len(data) > 64<<20-s.buffered || s.sessions[id] == nil && n >= window {
		return false
	}
	q := s.getLocked(id)
	if q == nil || q.stream || n < q.next || n-q.next >= window || q.pending[n] != nil {
		return false
	}
	if q.pending == nil {
		q.pending = make(map[uint64][]byte)
	}
	q.pending[n] = data
	s.buffered += len(data)
	if !q.draining && n == q.next {
		q.draining = true
		go s.drain(q)
	}
	return true
}
func (s *Server) drain(q *session) {
	for {
		s.mu.Lock()
		data := q.pending[q.next]
		if data == nil {
			q.draining = false
			s.mu.Unlock()
			return
		}
		// Leave the entry in place while the writer blocks. This rejects
		// duplicate sequence numbers and lets dropLocked release the charge.
		s.mu.Unlock()
		_, err := q.wire.Write(data)
		s.mu.Lock()
		if s.sessions[q.id] != q {
			s.mu.Unlock()
			return
		}
		delete(q.pending, q.next)
		s.buffered -= len(data)
		if err != nil {
			s.dropLocked(q)
			s.mu.Unlock()
			return
		}
		q.next++
		q.timer.Stop()
		s.mu.Unlock()
	}
}

// A client can end a stream-one request with END_STREAM and still await its
// response. Closing just the upload pipe propagates EOF without cutting replies.
type splitStream struct {
	net.Conn
	reader net.Conn
}

func (c *splitStream) Read(p []byte) (int, error)        { return c.reader.Read(p) }
func (c *splitStream) SetReadDeadline(t time.Time) error { return c.reader.SetReadDeadline(t) }
func (c *splitStream) SetDeadline(t time.Time) error {
	if err := c.reader.SetReadDeadline(t); err != nil {
		return err
	}
	return c.Conn.SetWriteDeadline(t)
}
func (c *splitStream) Close() error { c.reader.Close(); return c.Conn.Close() }
