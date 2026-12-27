package manager

import (
	"context"
	"github.com/sagernet/sing/common/buf"
	M "github.com/sagernet/sing/common/metadata"
	"net/netip"
	"sync"
	"sync/atomic"
	"time"
)

// One clock per client and direction. Pacing is shared by all routed
// streams and packet associations, including ones opened before a live edit.
type bandwidth struct{ up, down clockBudget }
type clockBudget struct {
	rate    atomic.Uint32
	mu      sync.Mutex
	next    time.Time
	changed chan struct{}
}

func (b *bandwidth) set(l ClientLimit) { b.up.set(l.Upload); b.down.set(l.Download) }
func (c *clockBudget) set(rate uint32) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.rate.Swap(rate) == rate {
		return
	}
	if c.changed != nil {
		close(c.changed)
	}
	c.changed = make(chan struct{})
	c.next = time.Time{}
}

type flowPacer struct {
	source netip.Addr
	*bandwidth
	group *ipGroup
	ctx   context.Context
	stop  context.CancelFunc
}

func newPacer(ctx context.Context, b *bandwidth) *flowPacer {
	ctx, cancel := context.WithCancel(ctx)
	return &flowPacer{bandwidth: b, ctx: ctx, stop: cancel}
}
func (c *clockBudget) wait(ctx context.Context, n int) error {
	if n <= 0 || c.rate.Load() == 0 {
		return nil
	}
	c.mu.Lock()
	rate := c.rate.Load()
	if rate == 0 {
		c.mu.Unlock()
		return nil
	}
	now := time.Now()
	if c.next.Before(now) {
		c.next = now
	}
	c.next = c.next.Add(time.Duration(int64(n) * 1e9 / (int64(rate) * 125000)))
	d, changed := time.Until(c.next), c.changed
	c.mu.Unlock()
	if d < time.Millisecond {
		return nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-changed:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
func (c *limitConn) Read(p []byte) (int, error) {
	if len(p) > 32768 && c.pace.up.rate.Load() != 0 {
		p = p[:32768]
	}
	n, e := c.Conn.Read(p)
	if n > 0 && !c.pace.group.touch() {
		return 0, errClientLimit
	}
	if err := c.pace.up.wait(c.pace.ctx, n); err != nil {
		return 0, err
	}
	return n, e
}
func (c *limitConn) Write(p []byte) (int, error) {
	if len(p) > 0 && !c.pace.group.touch() {
		return 0, errClientLimit
	}
	if c.pace.down.rate.Load() == 0 {
		return c.Conn.Write(p)
	}
	total := 0
	for len(p) > 0 {
		size := min(32768, len(p))
		if err := c.pace.down.wait(c.pace.ctx, size); err != nil {
			return total, err
		}
		if !c.pace.group.touch() {
			return total, errClientLimit
		}
		n, e := c.Conn.Write(p[:size])
		total += n
		if e != nil || n < size {
			return total, e
		}
		p = p[n:]
	}
	return total, nil
}
func (c *limitPacketConn) ReadPacket(b *buf.Buffer) (M.Socksaddr, error) {
	n := b.Len()
	addr, e := c.PacketConn.ReadPacket(b)
	if e == nil {
		if !c.pace.group.touch() {
			return addr, errClientLimit
		}
		e = c.pace.up.wait(c.pace.ctx, b.Len()-n)
	}
	return addr, e
}
func (c *limitPacketConn) WritePacket(b *buf.Buffer, d M.Socksaddr) error {
	if !c.pace.group.touch() {
		b.Release()
		return errClientLimit
	}
	if e := c.pace.down.wait(c.pace.ctx, b.Len()); e != nil {
		b.Release()
		return e
	}
	return c.PacketConn.WritePacket(b, d)
}
