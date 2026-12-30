package protocol

const maxPayloadSize = 32 * 1024 //32 KiB

const (
	OPEN uint16 = iota + 1
	OPEN_OK
	OPEN_ERROR
	DATA
	CLOSE
)

type Frame struct {
	Header  Header
	Payload []byte
}

type Header struct {
	MessageType   uint16
	ID            uint64
	ContentLength uint32
}
