package aria2

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"time"
)

// Node represents a single DHT node in the routing table.
type Node struct {
	PLEN            uint8
	CompactPeerInfo []byte // IP address + Port
	NodeID          []byte // 20 bytes
}

// DhtRoutingTable represents the entire DHT routing table file.
type DhtRoutingTable struct {
	Magic       uint16 // 0xa1a2
	FormatID    uint8  // 0x02
	Reserved1   [3]byte
	Version     uint16 // 0x0003
	MTime       uint64 // Time since epoch
	Reserved2   [8]byte
	LocalNodeID []byte // 20 bytes
	Reserved3   [4]byte
	NumNode     uint32
	Reserved4   [4]byte
	Nodes       []Node
}

// Encode writes the DhtRoutingTable struct to an io.Writer.
func (d *DhtRoutingTable) Encode(w io.Writer) error {
	buf := new(bytes.Buffer)

	// Header
	if err := binary.Write(buf, binary.BigEndian, d.Magic); err != nil {
		return err
	}
	if err := binary.Write(buf, binary.BigEndian, d.FormatID); err != nil {
		return err
	}
	if err := binary.Write(buf, binary.BigEndian, d.Reserved1); err != nil {
		return err
	}
	if err := binary.Write(buf, binary.BigEndian, d.Version); err != nil {
		return err
	}
	if err := binary.Write(buf, binary.BigEndian, d.MTime); err != nil {
		return err
	}
	if err := binary.Write(buf, binary.BigEndian, d.Reserved2); err != nil {
		return err
	}
	if _, err := buf.Write(d.LocalNodeID); err != nil {
		return err
	}
	if err := binary.Write(buf, binary.BigEndian, d.Reserved3); err != nil {
		return err
	}
	// Update NumNode before writing
	d.NumNode = uint32(len(d.Nodes))
	if err := binary.Write(buf, binary.BigEndian, d.NumNode); err != nil {
		return err
	}
	if err := binary.Write(buf, binary.BigEndian, d.Reserved4); err != nil {
		return err
	}

	// Nodes
	for _, node := range d.Nodes {
		if err := binary.Write(buf, binary.BigEndian, node.PLEN); err != nil {
			return err
		}
		// RSV (7 bytes)
		if err := binary.Write(buf, binary.BigEndian, [7]byte{}); err != nil {
			return err
		}
		if _, err := buf.Write(node.CompactPeerInfo); err != nil {
			return err
		}
		// RSV (24 - PLEN bytes)
		rsvPad := make([]byte, 24-node.PLEN)
		if _, err := buf.Write(rsvPad); err != nil {
			return err
		}
		if _, err := buf.Write(node.NodeID); err != nil {
			return err
		}
		// RSV (4 bytes)
		if err := binary.Write(buf, binary.BigEndian, [4]byte{}); err != nil {
			return err
		}
	}

	_, err := w.Write(buf.Bytes())
	return err
}

// Decode reads an io.Reader into a DhtRoutingTable struct.
func (d *DhtRoutingTable) Decode(r io.Reader) error {
	// Header
	if err := binary.Read(r, binary.BigEndian, &d.Magic); err != nil {
		return err
	}
	if d.Magic != 0xa1a2 {
		return fmt.Errorf("invalid magic number: %x", d.Magic)
	}
	if err := binary.Read(r, binary.BigEndian, &d.FormatID); err != nil {
		return err
	}
	if d.FormatID != 0x02 {
		return fmt.Errorf("invalid format ID: %x", d.FormatID)
	}
	if err := binary.Read(r, binary.BigEndian, &d.Reserved1); err != nil {
		return err
	}
	if err := binary.Read(r, binary.BigEndian, &d.Version); err != nil {
		return err
	}
	if d.Version != 0x0003 {
		return fmt.Errorf("invalid version: %x", d.Version)
	}
	if err := binary.Read(r, binary.BigEndian, &d.MTime); err != nil {
		return err
	}
	if err := binary.Read(r, binary.BigEndian, &d.Reserved2); err != nil {
		return err
	}

	d.LocalNodeID = make([]byte, 20)
	if _, err := io.ReadFull(r, d.LocalNodeID); err != nil {
		return err
	}
	if err := binary.Read(r, binary.BigEndian, &d.Reserved3); err != nil {
		return err
	}
	if err := binary.Read(r, binary.BigEndian, &d.NumNode); err != nil {
		return err
	}
	if err := binary.Read(r, binary.BigEndian, &d.Reserved4); err != nil {
		return err
	}

	// Nodes
	d.Nodes = make([]Node, d.NumNode)
	for i := uint32(0); i < d.NumNode; i++ {
		var node Node
		if err := binary.Read(r, binary.BigEndian, &node.PLEN); err != nil {
			return err
		}
		// Skip RSV (7 bytes)
		if _, err := io.CopyN(io.Discard, r, 7); err != nil {
			return err
		}
		node.CompactPeerInfo = make([]byte, node.PLEN)
		if _, err := io.ReadFull(r, node.CompactPeerInfo); err != nil {
			return err
		}
		// Skip RSV (24 - PLEN bytes)
		if _, err := io.CopyN(io.Discard, r, int64(24-node.PLEN)); err != nil {
			return err
		}
		node.NodeID = make([]byte, 20)
		if _, err := io.ReadFull(r, node.NodeID); err != nil {
			return err
		}
		// Skip RSV (4 bytes)
		if _, err := io.CopyN(io.Discard, r, 4); err != nil {
			return err
		}
		d.Nodes[i] = node
	}
	return nil
}

// Helper to create a dummy NodeID
func generateDummyNodeID(prefix string) []byte {
	id := make([]byte, 20)
	copy(id, []byte(prefix))
	return id
}

// compactPeerInfoFromNetAddr converts a net.UDPAddr to compact peer info.
func compactPeerInfoFromNetAddr(addr *net.UDPAddr) ([]byte, uint8, error) {
	if ipv4 := addr.IP.To4(); ipv4 != nil {
		compact := make([]byte, 6)
		copy(compact, ipv4)
		binary.BigEndian.PutUint16(compact[4:], uint16(addr.Port))
		return compact, 6, nil
	} else if ipv6 := addr.IP.To16(); ipv6 != nil {
		compact := make([]byte, 18)
		copy(compact, ipv6)
		binary.BigEndian.PutUint16(compact[16:], uint16(addr.Port))
		return compact, 18, nil
	}
	return nil, 0, fmt.Errorf("unsupported IP address type")
}

// netAddrFromCompactPeerInfo converts compact peer info to a net.UDPAddr.
func netAddrFromCompactPeerInfo(compact []byte) (*net.UDPAddr, error) {
	if len(compact) == 6 { // IPv4
		ip := net.IPv4(compact[0], compact[1], compact[2], compact[3])
		port := binary.BigEndian.Uint16(compact[4:])
		return &net.UDPAddr{IP: ip, Port: int(port)}, nil
	} else if len(compact) == 18 { // IPv6
		ip := make(net.IP, 16)
		copy(ip, compact[0:16])
		port := binary.BigEndian.Uint16(compact[16:])
		return &net.UDPAddr{IP: ip, Port: int(port)}, nil
	}
	return nil, fmt.Errorf("unsupported compact peer info length: %d", len(compact))
}

func Example() {
	// --- Encoding Example ---
	fmt.Println("--- Encoding Example ---")
	localNodeID := generateDummyNodeID("localnodeid-123456789")

	node1PeerInfo, plen1, _ := compactPeerInfoFromNetAddr(&net.UDPAddr{IP: net.ParseIP("192.168.1.1"), Port: 6881})
	node2PeerInfo, plen2, _ := compactPeerInfoFromNetAddr(&net.UDPAddr{IP: net.ParseIP("2001:0db8::1"), Port: 6882})

	dhtTableEncode := DhtRoutingTable{
		Magic:       0xa1a2,
		FormatID:    0x02,
		Version:     0x0003,
		MTime:       uint64(time.Now().Unix()),
		LocalNodeID: localNodeID,
		Nodes: []Node{
			{
				PLEN:            plen1,
				CompactPeerInfo: node1PeerInfo,
				NodeID:          generateDummyNodeID("node1-id-abcdefghij"),
			},
			{
				PLEN:            plen2,
				CompactPeerInfo: node2PeerInfo,
				NodeID:          generateDummyNodeID("node2-id-klmnopqrst"),
			},
		},
	}
	// Reserved fields are zeroed by default in Go slices/arrays.

	encodedBuffer := new(bytes.Buffer)
	err := dhtTableEncode.Encode(encodedBuffer)
	if err != nil {
		fmt.Printf("Error encoding: %v\n", err)
		return
	}
	fmt.Printf("Encoded file size: %d bytes\n", encodedBuffer.Len())
	// fmt.Printf("Encoded bytes (first 50): %x...\n", encodedBuffer.Bytes()[:50])

	// --- Decoding Example ---
	fmt.Println("\n--- Decoding Example ---")
	dhtTableDecode := DhtRoutingTable{}
	err = dhtTableDecode.Decode(bytes.NewReader(encodedBuffer.Bytes()))
	if err != nil {
		fmt.Printf("Error decoding: %v\n", err)
		return
	}

	fmt.Printf("Decoded Magic: 0x%x\n", dhtTableDecode.Magic)
	fmt.Printf("Decoded FormatID: 0x%x\n", dhtTableDecode.FormatID)
	fmt.Printf("Decoded Version: 0x%x\n", dhtTableDecode.Version)
	fmt.Printf("Decoded MTime: %v (%s)\n", dhtTableDecode.MTime, time.Unix(int64(dhtTableDecode.MTime), 0).UTC())
	fmt.Printf("Decoded LocalNodeID: %x\n", dhtTableDecode.LocalNodeID)
	fmt.Printf("Decoded NumNode: %d\n", dhtTableDecode.NumNode)

	for i, node := range dhtTableDecode.Nodes {
		fmt.Printf("  Node %d:\n", i+1)
		fmt.Printf("    PLEN: %d\n", node.PLEN)
		addr, err := netAddrFromCompactPeerInfo(node.CompactPeerInfo)
		if err != nil {
			fmt.Printf("    CompactPeerInfo: %x (Error parsing: %v)\n", node.CompactPeerInfo, err)
		} else {
			fmt.Printf("    CompactPeerInfo: %x (%s)\n", node.CompactPeerInfo, addr.String())
		}
		fmt.Printf("    NodeID: %x\n", node.NodeID)
	}

	// Example with an empty table
	fmt.Println("\n--- Encoding/Decoding Empty Table Example ---")
	emptyDhtTableEncode := DhtRoutingTable{
		Magic:       0xa1a2,
		FormatID:    0x02,
		Version:     0x0003,
		MTime:       uint64(time.Now().Unix()),
		LocalNodeID: localNodeID,
		Nodes:       []Node{}, // No nodes
	}
	emptyEncodedBuffer := new(bytes.Buffer)
	err = emptyDhtTableEncode.Encode(emptyEncodedBuffer)
	if err != nil {
		fmt.Printf("Error encoding empty table: %v\n", err)
		return
	}
	fmt.Printf("Empty table encoded size: %d bytes\n", emptyEncodedBuffer.Len())

	emptyDhtTableDecode := DhtRoutingTable{}
	err = emptyDhtTableDecode.Decode(bytes.NewReader(emptyEncodedBuffer.Bytes()))
	if err != nil {
		fmt.Printf("Error decoding empty table: %v\n", err)
		return
	}
	fmt.Printf("Decoded empty table NumNode: %d\n", emptyDhtTableDecode.NumNode)
	fmt.Printf("Decoded empty table Nodes count: %d\n", len(emptyDhtTableDecode.Nodes))
}
