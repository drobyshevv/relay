package protocol

import (
	"encoding/binary"
	"io"
	"slices"
)

func Encode(frame Frame) []byte {
	messageType := []byte{}
	binary.BigEndian.PutUint16(messageType, frame.Header.MessageType)

	id := []byte{}
	binary.BigEndian.PutUint64(id, frame.Header.ID)

	contentLength := []byte{}
	binary.BigEndian.PutUint32(contentLength, frame.Header.ContentLength)

	return slices.Concat(messageType, id, contentLength, frame.Payload)
}

func WriteFrame(w io.Writer, data []byte) error {
	_, err := w.Write(data)
	if err != nil {
		return err
	}
	return nil
}
