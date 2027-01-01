package tunnel

import "github.com/drobyshevv/relay/internal/protocol"

func (t *Tunnel) writer() error {
	for {
		select {
		case frame := <-t.outgoingFrames:
			data := protocol.Encode(frame)
			err := protocol.WriteFrame(t.conn, data)
			if err != nil {
				return err
			}
		case <-t.done:
			return nil
		}
	}
}
