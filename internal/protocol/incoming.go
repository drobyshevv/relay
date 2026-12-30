package protocol

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
)

func ReadHeader(r io.Reader) ([]byte, error) {
	rawHeader := make([]byte, 14)
	_, err := io.ReadFull(r, rawHeader)
	if err != nil {
		return nil, err
	}
	return rawHeader, nil
}

func DecodeHeader(rawHeader []byte) (Header, error) {
	parts := bytes.Fields(rawHeader)
	header := Header{}

	mType := binary.BigEndian.Uint16(parts[0])
	id := binary.BigEndian.Uint64(parts[1])
	contentLn := binary.BigEndian.Uint32(parts[2])

	header.MessageType = mType
	// rules
	header.ID = id
	// rules

	if contentLn > maxPayloadSize {
		return Header{}, fmt.Errorf("conten length exceeds the maximum size")
	}

	header.ContentLength = contentLn

	return header, nil
}

func ReadPayload(r io.Reader, contentLength uint32) ([]byte, error) {
	payloadBuf := make([]byte, contentLength)

	_, err := io.ReadFull(r, payloadBuf)
	if err != nil {
		return nil, err
	}

	return payloadBuf, nil
}
