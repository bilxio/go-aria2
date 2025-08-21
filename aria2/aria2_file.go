package aria2

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"strings"
)

// InFlightPiece represents a single "in-flight" piece entry in the .aria2 control file.
type InFlightPiece struct {
	Index               uint32
	Length              uint32 // Length of this piece
	PieceBitfieldLength uint32
	PieceBitfield       []byte // Actual piece bitfield bytes
}

// String provides a human-readable representation of an InFlightPiece.
func (p InFlightPiece) String() string {
	return fmt.Sprintf("  Index: %d, Length: %d, PieceBitfieldLength: %d, PieceBitfield: %x",
		p.Index, p.Length, p.PieceBitfieldLength, p.PieceBitfield)
}

// Aria2ControlFilePiece represents the entire .aria2 control file, based on the provided image format.
type Aria2ControlFilePiece struct {
	Version        uint16
	Extension      uint32
	InfoHashLength uint32
	InfoHash       []byte // Variable length, determined by InfoHashLength
	PieceLength    uint32 // Length of individual pieces (from torrent metadata)
	TotalLength    uint64 // Total size of the content
	UploadLength   uint64 // Total uploaded bytes
	BitfieldLength uint32
	Bitfield       []byte // Overall download bitfield (variable length)

	NumInFlightPiece uint32 // Number of InFlightPiece entries (auto-calculated during encode)
	InFlightPieces   []InFlightPiece
}

// String provides a human-readable representation of an Aria2ControlFilePiece.
func (a Aria2ControlFilePiece) String() string {
	var sb strings.Builder

	sb.WriteString("Aria2ControlFilePiece:\n")
	sb.WriteString(fmt.Sprintf("  Version: 0x%04x\n", a.Version))
	sb.WriteString(fmt.Sprintf("  Extension: 0x%08x\n", a.Extension))
	sb.WriteString(fmt.Sprintf("  InfoHashLength: %d\n", a.InfoHashLength)) // This will be the value from decoded file, or 0 if not decoded.
	sb.WriteString(fmt.Sprintf("  InfoHash: %x\n", a.InfoHash))
	sb.WriteString(fmt.Sprintf("  PieceLength: %d\n", a.PieceLength))
	sb.WriteString(fmt.Sprintf("  TotalLength: %d\n", a.TotalLength))
	sb.WriteString(fmt.Sprintf("  UploadLength: %d\n", a.UploadLength))
	sb.WriteString(fmt.Sprintf("  BitfieldLength: %d\n", a.BitfieldLength)) // This will be the value from decoded file, or 0 if not decoded.
	sb.WriteString(fmt.Sprintf("  Bitfield: %x\n", a.Bitfield))
	sb.WriteString(fmt.Sprintf("  NumInFlightPiece: %d\n", a.NumInFlightPiece)) // This will be the value from decoded file, or 0 if not decoded.

	sb.WriteString("  In-Flight Pieces:\n")
	if len(a.InFlightPieces) == 0 {
		sb.WriteString("    (none)\n")
	} else {
		for i, piece := range a.InFlightPieces {
			sb.WriteString(fmt.Sprintf("    Piece %d: %s\n", i, piece.String()))
		}
	}

	return sb.String()
}

// Encode writes the Aria2ControlFilePiece struct to an io.Writer.
func (a *Aria2ControlFilePiece) Encode(w io.Writer) error {
	buf := new(bytes.Buffer)

	// Header fields
	if err := binary.Write(buf, binary.BigEndian, a.Version); err != nil {
		return err
	}
	if err := binary.Write(buf, binary.BigEndian, a.Extension); err != nil {
		return err
	}

	// InfoHash and its length
	a.InfoHashLength = uint32(len(a.InfoHash)) // Update length before writing
	if err := binary.Write(buf, binary.BigEndian, a.InfoHashLength); err != nil {
		return err
	}
	if _, err := buf.Write(a.InfoHash); err != nil {
		return err
	}

	if err := binary.Write(buf, binary.BigEndian, a.PieceLength); err != nil {
		return err
	}
	if err := binary.Write(buf, binary.BigEndian, a.TotalLength); err != nil {
		return err
	}
	if err := binary.Write(buf, binary.BigEndian, a.UploadLength); err != nil {
		return err
	}

	// Bitfield and its length
	a.BitfieldLength = uint32(len(a.Bitfield)) // Update length before writing
	if err := binary.Write(buf, binary.BigEndian, a.BitfieldLength); err != nil {
		return err
	}
	if _, err := buf.Write(a.Bitfield); err != nil {
		return err
	}

	// In-Flight Pieces count
	a.NumInFlightPiece = uint32(len(a.InFlightPieces)) // Update count before writing
	if err := binary.Write(buf, binary.BigEndian, a.NumInFlightPiece); err != nil {
		return err
	}

	// In-Flight Pieces entries
	for _, piece := range a.InFlightPieces {
		if err := binary.Write(buf, binary.BigEndian, piece.Index); err != nil {
			return err
		}
		if err := binary.Write(buf, binary.BigEndian, piece.Length); err != nil {
			return err
		}
		// Piece Bitfield and its length
		piece.PieceBitfieldLength = uint32(len(piece.PieceBitfield)) // Update length before writing
		if err := binary.Write(buf, binary.BigEndian, piece.PieceBitfieldLength); err != nil {
			return err
		}
		if _, err := buf.Write(piece.PieceBitfield); err != nil {
			return err
		}
	}

	_, err := w.Write(buf.Bytes())
	return err
}

// Decode reads an io.Reader into an Aria2ControlFilePiece struct.
func (a *Aria2ControlFilePiece) Decode(r io.Reader) error {
	// Header fields
	if err := binary.Read(r, binary.BigEndian, &a.Version); err != nil {
		return err
	}
	if err := binary.Read(r, binary.BigEndian, &a.Extension); err != nil {
		return err
	}
	if err := binary.Read(r, binary.BigEndian, &a.InfoHashLength); err != nil {
		return err
	}

	a.InfoHash = make([]byte, a.InfoHashLength)
	if _, err := io.ReadFull(r, a.InfoHash); err != nil {
		return err
	}

	if err := binary.Read(r, binary.BigEndian, &a.PieceLength); err != nil {
		return err
	}
	if err := binary.Read(r, binary.BigEndian, &a.TotalLength); err != nil {
		return err
	}
	if err := binary.Read(r, binary.BigEndian, &a.UploadLength); err != nil {
		return err
	}
	if err := binary.Read(r, binary.BigEndian, &a.BitfieldLength); err != nil {
		return err
	}

	a.Bitfield = make([]byte, a.BitfieldLength)
	if _, err := io.ReadFull(r, a.Bitfield); err != nil {
		return err
	}

	if err := binary.Read(r, binary.BigEndian, &a.NumInFlightPiece); err != nil {
		return err
	}

	// In-Flight Pieces entries
	a.InFlightPieces = make([]InFlightPiece, a.NumInFlightPiece)
	for i := uint32(0); i < a.NumInFlightPiece; i++ {
		var piece InFlightPiece
		if err := binary.Read(r, binary.BigEndian, &piece.Index); err != nil {
			return err
		}
		if err := binary.Read(r, binary.BigEndian, &piece.Length); err != nil {
			return err
		}
		if err := binary.Read(r, binary.BigEndian, &piece.PieceBitfieldLength); err != nil {
			return err
		}
		piece.PieceBitfield = make([]byte, piece.PieceBitfieldLength)
		if _, err := io.ReadFull(r, piece.PieceBitfield); err != nil {
			return err
		}
		a.InFlightPieces[i] = piece
	}
	return nil
}

// Helper to create a dummy InfoHash (variable length, no fixed 20 bytes now)
func generateDummyInfoHashV2(content string) []byte {
	return []byte(content)
}
