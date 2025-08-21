package aria2

import (
	"bytes"
	"reflect"
	"testing"
)

func TestAria2ControlFilePieceEncodingDecoding(t *testing.T) {
	tests := []struct {
		name      string
		inputFile Aria2ControlFilePiece
	}{
		{
			name: "Basic file with two in-flight pieces",
			inputFile: Aria2ControlFilePiece{
				Version:      0x0001,
				Extension:    0x00000000,                                          // Typically zero for no extensions
				InfoHash:     generateDummyInfoHashV2("abcdef0123456789deadbeef"), // Example 24-byte hash
				PieceLength:  16384,                                               // 16KB
				TotalLength:  1024 * 1024 * 10,                                    // 10 MB
				UploadLength: 1024 * 1024 * 2,                                     // 2 MB uploaded
				Bitfield:     []byte{0xFF, 0xAA, 0x00, 0x55},                      // Example bitfield
				InFlightPieces: []InFlightPiece{
					{
						Index:         0,
						Length:        16384, // Full piece length
						PieceBitfield: []byte{0x01, 0x02},
					},
					{
						Index:         1,
						Length:        8192, // Partial piece
						PieceBitfield: []byte{0x03},
					},
				},
			},
		},
		{
			name: "Empty file (no in-flight pieces, empty bitfield, empty info hash)",
			inputFile: Aria2ControlFilePiece{
				Version:        0x0001,
				Extension:      0x00000000,
				InfoHash:       []byte{}, // Empty info hash
				PieceLength:    0,
				TotalLength:    0,
				UploadLength:   0,
				Bitfield:       []byte{},          // Empty bitfield
				InFlightPieces: []InFlightPiece{}, // No in-flight pieces
			},
		},
		{
			name: "File with longer info hash and bitfields",
			inputFile: Aria2ControlFilePiece{
				Version:      0x0001,
				Extension:    0x12345678,
				InfoHash:     generateDummyInfoHashV2("longlonglonginf0hashdata1234567890abcdef"), // Longer hash
				PieceLength:  65536,
				TotalLength:  0x1000000000, // Very large total length
				UploadLength: 0x0500000000,
				Bitfield:     bytes.Repeat([]byte{0x55}, 50), // 50-byte bitfield
				InFlightPieces: []InFlightPiece{
					{
						Index:         100,
						Length:        65536,
						PieceBitfield: bytes.Repeat([]byte{0xF0}, 10), // 10-byte piece bitfield
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encodedBuffer := new(bytes.Buffer)
			err := tt.inputFile.Encode(encodedBuffer)
			if err != nil {
				t.Fatalf("Encoding failed unexpectedly: %v", err)
			}
			t.Logf("Encoded file size for %q: %d bytes", tt.name, encodedBuffer.Len())

			decodedFile := Aria2ControlFilePiece{}
			err = decodedFile.Decode(bytes.NewReader(encodedBuffer.Bytes()))
			if err != nil {
				t.Fatalf("Decoding failed unexpectedly: %v", err)
			}

			// Perform detailed comparison of original vs. decoded
			if decodedFile.Version != tt.inputFile.Version {
				t.Errorf("Version mismatch: got 0x%x, want 0x%x", decodedFile.Version, tt.inputFile.Version)
			}
			if decodedFile.Extension != tt.inputFile.Extension {
				t.Errorf("Extension mismatch: got 0x%x, want 0x%x", decodedFile.Extension, tt.inputFile.Extension)
			}
			// InfoHashLength is calculated on encode, check InfoHash content
			if !bytes.Equal(decodedFile.InfoHash, tt.inputFile.InfoHash) {
				t.Errorf("InfoHash mismatch:\n  Got: %x (len %d)\n  Want: %x (len %d)",
					decodedFile.InfoHash, len(decodedFile.InfoHash), tt.inputFile.InfoHash, len(tt.inputFile.InfoHash))
			}
			if decodedFile.PieceLength != tt.inputFile.PieceLength {
				t.Errorf("PieceLength mismatch: got %d, want %d", decodedFile.PieceLength, tt.inputFile.PieceLength)
			}
			if decodedFile.TotalLength != tt.inputFile.TotalLength {
				t.Errorf("TotalLength mismatch: got %d, want %d", decodedFile.TotalLength, tt.inputFile.TotalLength)
			}
			if decodedFile.UploadLength != tt.inputFile.UploadLength {
				t.Errorf("UploadLength mismatch: got %d, want %d", decodedFile.UploadLength, tt.inputFile.UploadLength)
			}
			// BitfieldLength is calculated on encode, check Bitfield content
			if !bytes.Equal(decodedFile.Bitfield, tt.inputFile.Bitfield) {
				t.Errorf("Bitfield mismatch:\n  Got: %x (len %d)\n  Want: %x (len %d)",
					decodedFile.Bitfield, len(decodedFile.Bitfield), tt.inputFile.Bitfield, len(tt.inputFile.Bitfield))
			}

			if len(decodedFile.InFlightPieces) != len(tt.inputFile.InFlightPieces) {
				t.Errorf("InFlightPieces count mismatch: got %d, want %d", len(decodedFile.InFlightPieces), len(tt.inputFile.InFlightPieces))
			} else {
				for i := range tt.inputFile.InFlightPieces {
					expectedPiece := tt.inputFile.InFlightPieces[i]
					actualPiece := decodedFile.InFlightPieces[i]
					// PieceBitfieldLength is calculated on encode, check content
					if !reflect.DeepEqual(actualPiece.Index, expectedPiece.Index) ||
						!reflect.DeepEqual(actualPiece.Length, expectedPiece.Length) ||
						!bytes.Equal(actualPiece.PieceBitfield, expectedPiece.PieceBitfield) {
						t.Errorf("InFlightPiece %d mismatch:\n  Got: %+v (BitfieldLen %d)\n  Want: %+v (BitfieldLen %d)",
							i, actualPiece, len(actualPiece.PieceBitfield), expectedPiece, len(expectedPiece.PieceBitfield))
					}
				}
			}
		})
	}
}
