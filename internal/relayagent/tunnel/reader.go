package tunnel

import "github.com/drobyshevv/relay/internal/protocol"

func (t *Tunnel) reader() error {
	for {
		rawHeader, err := protocol.ReadHeader(t.conn)
		if err != nil {
			return err
		}

		header, err := protocol.DecodeHeader(rawHeader)
		if err != nil {
			return err
		}

		payload, err := protocol.ReadPayload(t.conn, header.ContentLength)
		if err != nil {
			return err
		}

		frame := protocol.Frame{
			Header:  header,
			Payload: payload,
		}

		t.incomingFrames <- frame
	}
}
