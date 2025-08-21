package aria2

import (
	"fmt"
	"strings"
)

// PlotBitfield generates an ASCII art representation of the bitfield.
// It tries to mimic the grid layout shown in the aria2 UI, using box characters.
// `piecesPerRow` determines how many piece blocks are displayed per line.
func PlotBitfield(bitfield []byte, piecesPerRow int) string {
	if len(bitfield) == 0 {
		return "Bitfield is empty, no progress to display.\n"
	}
	if piecesPerRow <= 0 {
		piecesPerRow = 40 // Default to 40 if invalid input
	}

	var sb strings.Builder
	totalPieces := len(bitfield) * 8

	sb.WriteString("Block Progress:\n")
	sb.WriteString(fmt.Sprintf("Total Pieces: %d\n", totalPieces))
	sb.WriteString(fmt.Sprintf("Pieces per row: %d\n", piecesPerRow))
	sb.WriteString("Legend: [\u2588] = Completed, [ ] = Incomplete\n\n") // Using Unicode block characters

	for i := 0; i < totalPieces; i++ {
		byteIndex := i / 8
		bitIndex := uint(i % 8) // Bit position within the byte

		if byteIndex >= len(bitfield) {
			// Should not happen with correct totalPieces calculation
			break
		}

		// Check if the bit is set (piece is complete)
		// Torrent bitfields typically use MSB (most significant bit) first for piece index 0
		isComplete := (bitfield[byteIndex]>>(7-bitIndex))&1 != 0

		if isComplete {
			sb.WriteString("[\u2588]") // Filled block in a box
		} else {
			sb.WriteString("[ ]") // Empty block in a box
		}

		// Newline for new rows
		if (i+1)%piecesPerRow == 0 {
			sb.WriteString("\n")
		}
	}
	sb.WriteString("\n") // Ensure a final newline if the last row isn't full
	return sb.String()
}
