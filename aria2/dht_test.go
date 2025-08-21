package aria2

import (
	"bytes"
	"net"
	"reflect"
	"testing"
	"time"
)

func TestDhtRoutingTableEncodingDecoding(t *testing.T) {
	localNodeID := generateDummyNodeID("localnodeid-123456789")

	node1PeerInfo, plen1, err := compactPeerInfoFromNetAddr(&net.UDPAddr{IP: net.ParseIP("192.168.1.1"), Port: 6881})
	if err != nil {
		t.Fatalf("failed to create node1 peer info: %v", err)
	}
	node2PeerInfo, plen2, err := compactPeerInfoFromNetAddr(&net.UDPAddr{IP: net.ParseIP("2001:0db8::1"), Port: 6882})
	if err != nil {
		t.Fatalf("failed to create node2 peer info: %v", err)
	}

	testMTime := uint64(time.Now().Unix()) // Use a fixed time for reproducibility if needed, or current time for round-trip

	dhtTableEncode := DhtRoutingTable{
		Magic:       0xa1a2,
		FormatID:    0x02,
		Version:     0x0003,
		MTime:       testMTime,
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

	encodedBuffer := new(bytes.Buffer)
	err = dhtTableEncode.Encode(encodedBuffer)
	if err != nil {
		t.Fatalf("Error encoding DHT table: %v", err)
	}
	t.Logf("Encoded file size: %d bytes", encodedBuffer.Len())

	// --- Decoding Test ---
	dhtTableDecode := DhtRoutingTable{}
	err = dhtTableDecode.Decode(bytes.NewReader(encodedBuffer.Bytes()))
	if err != nil {
		t.Fatalf("Error decoding DHT table: %v", err)
	}

	// Assertions for decoded data
	if dhtTableDecode.Magic != dhtTableEncode.Magic {
		t.Errorf("Magic mismatch: got 0x%x, want 0x%x", dhtTableDecode.Magic, dhtTableEncode.Magic)
	}
	if dhtTableDecode.FormatID != dhtTableEncode.FormatID {
		t.Errorf("FormatID mismatch: got 0x%x, want 0x%x", dhtTableDecode.FormatID, dhtTableEncode.FormatID)
	}
	if dhtTableDecode.Version != dhtTableEncode.Version {
		t.Errorf("Version mismatch: got 0x%x, want 0x%x", dhtTableDecode.Version, dhtTableEncode.Version)
	}
	if dhtTableDecode.MTime != dhtTableEncode.MTime {
		t.Errorf("MTime mismatch: got %d, want %d", dhtTableDecode.MTime, dhtTableEncode.MTime)
	}
	if !bytes.Equal(dhtTableDecode.LocalNodeID, dhtTableEncode.LocalNodeID) {
		t.Errorf("LocalNodeID mismatch: got %x, want %x", dhtTableDecode.LocalNodeID, dhtTableEncode.LocalNodeID)
	}
	if dhtTableDecode.NumNode != uint32(len(dhtTableEncode.Nodes)) { // NumNode is set during encoding
		t.Errorf("NumNode mismatch: got %d, want %d", dhtTableDecode.NumNode, len(dhtTableEncode.Nodes))
	}
	if len(dhtTableDecode.Nodes) != len(dhtTableEncode.Nodes) {
		t.Errorf("Nodes count mismatch: got %d, want %d", len(dhtTableDecode.Nodes), len(dhtTableEncode.Nodes))
	}

	for i := range dhtTableEncode.Nodes {
		expectedNode := dhtTableEncode.Nodes[i]
		actualNode := dhtTableDecode.Nodes[i]

		if actualNode.PLEN != expectedNode.PLEN {
			t.Errorf("Node %d PLEN mismatch: got %d, want %d", i, actualNode.PLEN, expectedNode.PLEN)
		}
		if !bytes.Equal(actualNode.CompactPeerInfo, expectedNode.CompactPeerInfo) {
			t.Errorf("Node %d CompactPeerInfo mismatch: got %x, want %x", i, actualNode.CompactPeerInfo, expectedNode.CompactPeerInfo)
		}
		if !bytes.Equal(actualNode.NodeID, expectedNode.NodeID) {
			t.Errorf("Node %d NodeID mismatch: got %x, want %x", i, actualNode.NodeID, expectedNode.NodeID)
		}
		// Optionally, verify address parsing
		expectedAddr, _ := netAddrFromCompactPeerInfo(expectedNode.CompactPeerInfo)
		actualAddr, _ := netAddrFromCompactPeerInfo(actualNode.CompactPeerInfo)
		if !reflect.DeepEqual(expectedAddr, actualAddr) {
			t.Errorf("Node %d parsed address mismatch: got %v, want %v", i, actualAddr, expectedAddr)
		}
	}
}

func TestDhtRoutingTableEmptyNodes(t *testing.T) {
	localNodeID := generateDummyNodeID("empty-table-local-node")
	testMTime := uint64(time.Now().Unix())

	emptyDhtTableEncode := DhtRoutingTable{
		Magic:       0xa1a2,
		FormatID:    0x02,
		Version:     0x0003,
		MTime:       testMTime,
		LocalNodeID: localNodeID,
		Nodes:       []Node{}, // No nodes
	}

	emptyEncodedBuffer := new(bytes.Buffer)
	err := emptyDhtTableEncode.Encode(emptyEncodedBuffer)
	if err != nil {
		t.Fatalf("Error encoding empty table: %v", err)
	}
	t.Logf("Empty table encoded size: %d bytes", emptyEncodedBuffer.Len())

	emptyDhtTableDecode := DhtRoutingTable{}
	err = emptyDhtTableDecode.Decode(bytes.NewReader(emptyEncodedBuffer.Bytes()))
	if err != nil {
		t.Fatalf("Error decoding empty table: %v", err)
	}

	if emptyDhtTableDecode.NumNode != 0 {
		t.Errorf("NumNode mismatch for empty table: got %d, want 0", emptyDhtTableDecode.NumNode)
	}
	if len(emptyDhtTableDecode.Nodes) != 0 {
		t.Errorf("Nodes count mismatch for empty table: got %d, want 0", len(emptyDhtTableDecode.Nodes))
	}
}

func TestDhtRoutingTableInvalidMagic(t *testing.T) {
	dhtTable := DhtRoutingTable{
		Magic:       0xffff, // Invalid magic
		FormatID:    0x02,
		Version:     0x0003,
		MTime:       uint64(time.Now().Unix()),
		LocalNodeID: generateDummyNodeID("dummy"),
		Nodes:       []Node{},
	}
	encodedBuffer := new(bytes.Buffer)
	err := dhtTable.Encode(encodedBuffer)
	if err != nil {
		t.Fatalf("Encoding failed for invalid magic test: %v", err)
	}

	dhtTableDecode := DhtRoutingTable{}
	err = dhtTableDecode.Decode(bytes.NewReader(encodedBuffer.Bytes()))
	if err == nil || err.Error() != "invalid magic number: ffff" {
		t.Errorf("Expected invalid magic number error, got %v", err)
	}
}

func TestDhtRoutingTableInvalidFormatID(t *testing.T) {
	dhtTable := DhtRoutingTable{
		Magic:       0xa1a2,
		FormatID:    0xff, // Invalid FormatID
		Version:     0x0003,
		MTime:       uint64(time.Now().Unix()),
		LocalNodeID: generateDummyNodeID("dummy"),
		Nodes:       []Node{},
	}
	encodedBuffer := new(bytes.Buffer)
	err := dhtTable.Encode(encodedBuffer)
	if err != nil {
		t.Fatalf("Encoding failed for invalid format ID test: %v", err)
	}

	dhtTableDecode := DhtRoutingTable{}
	err = dhtTableDecode.Decode(bytes.NewReader(encodedBuffer.Bytes()))
	if err == nil || err.Error() != "invalid format ID: ff" {
		t.Errorf("Expected invalid format ID error, got %v", err)
	}
}

func TestDhtRoutingTableInvalidVersion(t *testing.T) {
	dhtTable := DhtRoutingTable{
		Magic:       0xa1a2,
		FormatID:    0x02,
		Version:     0xffff, // Invalid Version
		MTime:       uint64(time.Now().Unix()),
		LocalNodeID: generateDummyNodeID("dummy"),
		Nodes:       []Node{},
	}
	encodedBuffer := new(bytes.Buffer)
	err := dhtTable.Encode(encodedBuffer)
	if err != nil {
		t.Fatalf("Encoding failed for invalid version test: %v", err)
	}

	dhtTableDecode := DhtRoutingTable{}
	err = dhtTableDecode.Decode(bytes.NewReader(encodedBuffer.Bytes()))
	if err == nil || err.Error() != "invalid version: ffff" {
		t.Errorf("Expected invalid version error, got %v", err)
	}
}
