package gctl

import (
	"crypto/subtle"
	"encoding/binary"
	"errors"
)

const (
	FrameLen      = 55
	Magic         = uint32(0x4743544c)
	EpochDeltaRef = int64(725846400)

	magicOffset    = 0
	sequenceOffset = 4
	unixTSOffset   = 6
	epochOffset    = 14
	pcr0Offset     = 22
	statusOffset   = 54
)

var (
	ErrFrameLen       = errors.New("gctl: frame length must be exactly 55 bytes")
	ErrWallZeroStatus = errors.New("gctl: nonzero status flag (WallZero 0x4f, code 79)")
	ErrMagic          = errors.New("gctl: invalid magic (expected 0x4743544c)")
	ErrSeqMismatch    = errors.New("gctl: sequence mismatch")
	ErrChronosDrift   = errors.New("gctl: clock delta mismatch")
	ErrPCR0Mismatch   = errors.New("gctl: canonical PCR0 mismatch")

	// ErrWallZero is an alias for the nonzero-status WallZero verdict.
	ErrWallZero = ErrWallZeroStatus
)

var canonicalPCR0 = [32]byte{
	0x2e, 0xb5, 0xc1, 0xef, 0x19, 0x9c, 0xfb, 0xab,
	0xe0, 0x0b, 0x78, 0x9f, 0xa5, 0x4b, 0x6c, 0x45,
	0x32, 0x02, 0xfa, 0xf6, 0x7e, 0xff, 0x1d, 0x5d,
	0x50, 0x92, 0xc7, 0xc2, 0x75, 0xe7, 0x3c, 0xd6,
}

type GCTLFrame struct {
	Magic       uint32
	Sequence    uint16
	UnixTS      int64
	Epoch1993TS int64
	PCR0        [32]byte
	StatusFlag  uint8
}

// ParseFrame validates a complete GCTL datagram and writes parsed fields to out.
// A nil out is allowed when the caller only needs validation. The successful
// path does not allocate, and out is not modified unless the frame is valid.
func ParseFrame(pkt []byte, expectedSeq uint16, out *GCTLFrame) error {
	if len(pkt) != FrameLen {
		return ErrFrameLen
	}
	if pkt[statusOffset] != 0 {
		return ErrWallZeroStatus
	}
	if binary.BigEndian.Uint32(pkt[magicOffset:sequenceOffset]) != Magic {
		return ErrMagic
	}
	sequence := binary.BigEndian.Uint16(pkt[sequenceOffset:unixTSOffset])
	if sequence != expectedSeq {
		return ErrSeqMismatch
	}

	unixTS := int64(binary.BigEndian.Uint64(pkt[unixTSOffset:epochOffset]))
	epoch1993TS := int64(binary.BigEndian.Uint64(pkt[epochOffset:pcr0Offset]))
	const maxInt64 = int64(1<<63 - 1)
	if epoch1993TS > maxInt64-EpochDeltaRef || epoch1993TS+EpochDeltaRef != unixTS {
		return ErrChronosDrift
	}
	if subtle.ConstantTimeCompare(pkt[pcr0Offset:statusOffset], canonicalPCR0[:]) != 1 {
		return ErrPCR0Mismatch
	}

	if out != nil {
		var parsed GCTLFrame
		parsed.Magic = Magic
		parsed.Sequence = sequence
		parsed.UnixTS = unixTS
		parsed.Epoch1993TS = epoch1993TS
		copy(parsed.PCR0[:], pkt[pcr0Offset:statusOffset])
		parsed.StatusFlag = pkt[statusOffset]
		*out = parsed
	}
	return nil
}

// BuildFrame encodes a GCTL datagram into outBuf using the fixed wire offsets.
func BuildFrame(seq uint16, unixTS, epoch1993TS int64, pcr0 [32]byte, status uint8, outBuf *[FrameLen]byte) {
	binary.BigEndian.PutUint32(outBuf[magicOffset:sequenceOffset], Magic)
	binary.BigEndian.PutUint16(outBuf[sequenceOffset:unixTSOffset], seq)
	binary.BigEndian.PutUint64(outBuf[unixTSOffset:epochOffset], uint64(unixTS))
	binary.BigEndian.PutUint64(outBuf[epochOffset:pcr0Offset], uint64(epoch1993TS))
	copy(outBuf[pcr0Offset:statusOffset], pcr0[:])
	outBuf[statusOffset] = status
}
