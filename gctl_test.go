package gctl

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"
)

const (
	testSequence = uint16(0x0027)
	testUnixTS   = int64(1798132800)
	testEpochTS  = testUnixTS - EpochDeltaRef
)

func validFrame() [FrameLen]byte {
	var frame [FrameLen]byte
	BuildFrame(testSequence, testUnixTS, testEpochTS, canonicalPCR0, 0, &frame)
	return frame
}

func TestBuildFrameWireOffsets(t *testing.T) {
	frame := validFrame()
	if got := frame[:6]; string(got) != "GCTL\x00\x27" {
		t.Fatalf("magic/sequence bytes = % x, want 47 43 54 4c 00 27", got)
	}
	if got := int64(binary.BigEndian.Uint64(frame[6:14])); got != testUnixTS {
		t.Fatalf("unix timestamp = %d, want %d", got, testUnixTS)
	}
	if got := int64(binary.BigEndian.Uint64(frame[14:22])); got != testEpochTS {
		t.Fatalf("1993 timestamp = %d, want %d", got, testEpochTS)
	}
	if !bytes.Equal(frame[22:54], canonicalPCR0[:]) {
		t.Fatal("PCR0 bytes do not occupy offsets 22..53")
	}
	if frame[54] != 0 {
		t.Fatalf("status byte = %#x, want 0", frame[54])
	}
}

func TestParseFrame(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*[FrameLen]byte)
		length  int
		wantErr error
	}{
		{name: "valid Seq 039", length: FrameLen},
		{name: "short frame", length: FrameLen - 1, wantErr: ErrFrameLen},
		{name: "long frame", length: FrameLen + 1, wantErr: ErrFrameLen},
		{
			name:    "bad magic",
			length:  FrameLen,
			mutate:  func(frame *[FrameLen]byte) { frame[0] ^= 0xff },
			wantErr: ErrMagic,
		},
		{
			name:    "sequence mismatch",
			length:  FrameLen,
			mutate:  func(frame *[FrameLen]byte) { binary.BigEndian.PutUint16(frame[4:6], 0x0026) },
			wantErr: ErrSeqMismatch,
		},
		{
			name:   "clock drift",
			length: FrameLen,
			mutate: func(frame *[FrameLen]byte) {
				binary.BigEndian.PutUint64(frame[6:14], uint64(testUnixTS+1))
			},
			wantErr: ErrChronosDrift,
		},
		{
			name:   "clock subtraction overflow",
			length: FrameLen,
			mutate: func(frame *[FrameLen]byte) {
				const maxInt64 = int64(1<<63 - 1)
				const minInt64 = -maxInt64 - 1
				unixTS := minInt64 + EpochDeltaRef - 1
				binary.BigEndian.PutUint64(frame[6:14], uint64(unixTS))
				binary.BigEndian.PutUint64(frame[14:22], uint64(maxInt64))
			},
			wantErr: ErrChronosDrift,
		},
		{
			name:    "tampered PCR0",
			length:  FrameLen,
			mutate:  func(frame *[FrameLen]byte) { frame[22] ^= 0xff },
			wantErr: ErrPCR0Mismatch,
		},
		{
			name:    "WallZero status",
			length:  FrameLen,
			mutate:  func(frame *[FrameLen]byte) { frame[54] = 0x4f },
			wantErr: ErrWallZeroStatus,
		},
		{
			name:    "any nonzero status",
			length:  FrameLen,
			mutate:  func(frame *[FrameLen]byte) { frame[54] = 1 },
			wantErr: ErrWallZero,
		},
		{
			name:   "WallZero status precedence",
			length: FrameLen,
			mutate: func(frame *[FrameLen]byte) {
				frame[0] = 0
				frame[54] = 0xff
			},
			wantErr: ErrWallZeroStatus,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			frame := validFrame()
			if test.mutate != nil {
				test.mutate(&frame)
			}
			pkt := frame[:]
			if test.length > len(pkt) {
				pkt = append(pkt, 0)
			}

			var out GCTLFrame
			err := ParseFrame(pkt[:test.length], testSequence, &out)
			if test.wantErr != nil {
				if !errors.Is(err, test.wantErr) {
					t.Fatalf("ParseFrame() error = %v, want %v", err, test.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseFrame() error = %v", err)
			}
			if out.Magic != Magic || out.Sequence != testSequence {
				t.Fatalf("unexpected header fields: %+v", out)
			}
			if out.UnixTS != testUnixTS || out.Epoch1993TS != testEpochTS {
				t.Fatalf("unexpected timestamps: %+v", out)
			}
			if out.PCR0 != canonicalPCR0 || out.StatusFlag != 0 {
				t.Fatalf("unexpected integrity fields: %+v", out)
			}
		})
	}
}

func TestParseFramePreservesSignedTimestamps(t *testing.T) {
	const epoch1993TS = int64(-800000000)
	const unixTS = epoch1993TS + EpochDeltaRef
	var frame [FrameLen]byte
	BuildFrame(testSequence, unixTS, epoch1993TS, canonicalPCR0, 0, &frame)
	var out GCTLFrame

	if err := ParseFrame(frame[:], testSequence, &out); err != nil {
		t.Fatalf("ParseFrame() error = %v", err)
	}
	if out.UnixTS != unixTS || out.Epoch1993TS != epoch1993TS {
		t.Fatalf("signed timestamps not preserved: %+v", out)
	}
}

func TestParseFrameDoesNotWriteOnError(t *testing.T) {
	frame := validFrame()
	frame[54] = 0x4f
	out := GCTLFrame{Sequence: 0xffff}

	if err := ParseFrame(frame[:], testSequence, &out); !errors.Is(err, ErrWallZeroStatus) {
		t.Fatalf("ParseFrame() error = %v, want %v", err, ErrWallZeroStatus)
	}
	if out.Sequence != 0xffff {
		t.Fatalf("output modified on error: %+v", out)
	}
}

func TestParseFrameAllowsNilOutput(t *testing.T) {
	frame := validFrame()
	if err := ParseFrame(frame[:], testSequence, nil); err != nil {
		t.Fatalf("ParseFrame() validation-only call error = %v", err)
	}
}

func TestParseFrameAllocs(t *testing.T) {
	frame := validFrame()
	var out GCTLFrame
	allocs := testing.AllocsPerRun(1000, func() {
		if err := ParseFrame(frame[:], testSequence, &out); err != nil {
			panic(err)
		}
	})
	if allocs != 0 {
		t.Fatalf("successful parse allocations = %v, want 0", allocs)
	}
}

func BenchmarkParseFrame(b *testing.B) {
	frame := validFrame()
	var out GCTLFrame
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := ParseFrame(frame[:], testSequence, &out); err != nil {
			b.Fatal(err)
		}
	}
}
