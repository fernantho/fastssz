package ssz

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestTreeFromChunks(t *testing.T) {
	chunks := [][]byte{
		{0x01, 0x01},
		{0x02, 0x02},
		{0x03, 0x03},
		{0x00, 0x00},
	}

	r, err := TreeFromChunks(chunks)
	if err != nil {
		t.Errorf("Failed to construct tree: %v\n", err)
	}
	for i := 4; i < 8; i++ {
		l, err := r.Get(i)
		if err != nil {
			t.Errorf("Failed getting leaf: %v\n", err)
		}
		if !bytes.Equal(l.value, chunks[i-4]) {
			t.Errorf("Incorrect leaf at index %d\n", i)
		}
	}
}

func TestHashTree(t *testing.T) {
	expectedRootHex := "6621edd5d039d27d1ced186d57691a04903ac79b389187c2d453b5d3cd65180e"
	expectedRoot, err := hex.DecodeString(expectedRootHex)
	if err != nil {
		t.Errorf("Failed to decode hex string\n")
	}

	chunks := [][]byte{
		{0x01, 0x01},
		{0x02, 0x02},
		{0x03, 0x03},
		{0x00, 0x00},
	}

	r, err := TreeFromChunks(chunks)
	if err != nil {
		t.Errorf("Failed to construct tree: %v\n", err)
	}

	h := r.Hash()
	if !bytes.Equal(h, expectedRoot) {
		t.Errorf("Computed hash is incorrect. Expected %s, got %s\n", expectedRootHex, hex.EncodeToString(h))
	}
}

func TestProve(t *testing.T) {
	expectedProofHex := []string{
		"0000",
		"5db57a86b859d1c286b5f1f585048bf8f6b5e626573a8dc728ed5080f6f43e2c",
	}
	chunks := [][]byte{
		{0x01, 0x01},
		{0x02, 0x02},
		{0x03, 0x03},
		{0x00, 0x00},
	}

	r, err := TreeFromChunks(chunks)
	if err != nil {
		t.Errorf("Failed to construct tree: %v\n", err)
	}

	p, err := r.Prove(6)
	if err != nil {
		t.Errorf("Failed to generate proof: %v\n", err)
	}

	if p.Index != 6 {
		t.Errorf("Proof has invalid index. Expected %d, got %d\n", 6, p.Index)
	}
	if !bytes.Equal(p.Leaf, chunks[2]) {
		t.Errorf("Proof has invalid leaf. Expected %v, got %v\n", chunks[2], p.Leaf)
	}
	if len(p.Hashes) != len(expectedProofHex) {
		t.Errorf("Proof has invalid length. Expected %d, got %d\n", len(expectedProofHex), len(p.Hashes))
	}

	for i, n := range p.Hashes {
		e, err := hex.DecodeString(expectedProofHex[i])
		if err != nil {
			t.Errorf("Failed to decode hex string: %v\n", err)
		}
		if !bytes.Equal(e, n) {
			t.Errorf("Invalid proof item. Expected %s, got %s\n", expectedProofHex[i], hex.EncodeToString(n))
		}
	}
}

func TestProveMulti(t *testing.T) {
	chunks := [][]byte{
		{0x01, 0x01},
		{0x02, 0x02},
		{0x03, 0x03},
		{0x04, 0x04},
	}

	r, err := TreeFromChunks(chunks)
	if err != nil {
		t.Errorf("Failed to construct tree: %v\n", err)
	}

	p, err := r.ProveMulti([]int{6, 7})
	if err != nil {
		t.Errorf("Failed to generate proof: %v\n", err)
	}

	if len(p.Hashes) != 1 {
		t.Errorf("Incorrect number of hashes in proof. Expected 1, got %d\n", len(p.Hashes))
	}
}

func TestGetRequiredIndices(t *testing.T) {
	indices := []int{10, 48, 49}
	expected := []int{25, 13, 11, 7, 4}
	req := getRequiredIndices(indices)
	if len(expected) != len(req) {
		t.Fatalf("Required indices has wrong length. Expected %d, got %d\n", len(expected), len(req))
	}
	for i, r := range req {
		if r != expected[i] {
			t.Errorf("Invalid required index. Expected %d, got %d\n", expected[i], r)
		}
	}
}

// TestSparseTreeFromNodes verifies that sparse tree produces the same root hash
// as the full tree with padding.
func TestSparseTreeFromNodes(t *testing.T) {
	testCases := []struct {
		name      string
		numLeaves int
		limit     int
	}{
		{"1 leaf, limit 1", 1, 1},
		{"1 leaf, limit 2", 1, 2},
		{"1 leaf, limit 4", 1, 4},
		{"1 leaf, limit 8", 1, 8},
		{"2 leaves, limit 2", 2, 2},
		{"2 leaves, limit 4", 2, 4},
		{"2 leaves, limit 8", 2, 8},
		{"3 leaves, limit 4", 3, 4},
		{"3 leaves, limit 8", 3, 8},
		{"4 leaves, limit 4", 4, 4},
		{"4 leaves, limit 8", 4, 8},
		{"5 leaves, limit 8", 5, 8},
		{"7 leaves, limit 8", 7, 8},
		{"8 leaves, limit 8", 8, 8},
		{"1 leaf, limit 16", 1, 16},
		{"10 leaves, limit 16", 10, 16},
		{"15 leaves, limit 16", 15, 16},
		{"16 leaves, limit 16", 16, 16},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create leaves with unique values
			leaves := make([]*Node, tc.numLeaves)
			for i := 0; i < tc.numLeaves; i++ {
				buf := make([]byte, 32)
				buf[0] = byte(i + 1)
				leaves[i] = NewNodeWithValue(buf)
			}

			// Build sparse tree
			sparseTree, err := SparseTreeFromNodes(leaves, tc.limit)
			if err != nil {
				t.Fatalf("SparseTreeFromNodes failed: %v", err)
			}

			// Build full tree with empty leaves padding
			fullLeaves := make([]*Node, tc.limit)
			emptyLeaf := NewNodeWithValue(make([]byte, 32))
			for i := 0; i < tc.limit; i++ {
				if i < tc.numLeaves {
					fullLeaves[i] = leaves[i]
				} else {
					fullLeaves[i] = emptyLeaf
				}
			}
			fullTree, err := TreeFromNodes(fullLeaves)
			if err != nil {
				t.Fatalf("TreeFromNodes failed: %v", err)
			}

			// Compare hashes
			sparseHash := sparseTree.Hash()
			fullHash := fullTree.Hash()
			if !bytes.Equal(sparseHash, fullHash) {
				t.Errorf("Hash mismatch: sparse=%x, full=%x", sparseHash, fullHash)
			}
		})
	}
}

// TestSparseTreeFromNodesEmpty tests edge case of no leaves
func TestSparseTreeFromNodesEmpty(t *testing.T) {
	limits := []int{1, 2, 4, 8, 16}
	for _, limit := range limits {
		t.Run("limit="+string(rune('0'+limit)), func(t *testing.T) {
			// Empty leaves should return zero hash at appropriate depth
			tree, err := SparseTreeFromNodes([]*Node{}, limit)
			if err != nil {
				t.Fatalf("SparseTreeFromNodes failed: %v", err)
			}

			// Build equivalent full tree of empty leaves
			emptyLeaf := NewNodeWithValue(make([]byte, 32))
			fullLeaves := make([]*Node, limit)
			for i := 0; i < limit; i++ {
				fullLeaves[i] = emptyLeaf
			}
			fullTree, err := TreeFromNodes(fullLeaves)
			if err != nil {
				t.Fatalf("TreeFromNodes failed: %v", err)
			}

			if !bytes.Equal(tree.Hash(), fullTree.Hash()) {
				t.Errorf("Empty sparse tree hash doesn't match full empty tree")
			}
		})
	}
}

// TestSparseTreeFromNodesWithMixin tests the mixin variant
func TestSparseTreeFromNodesWithMixin(t *testing.T) {
	// Create 3 leaves with limit 8
	leaves := make([]*Node, 3)
	for i := 0; i < 3; i++ {
		buf := make([]byte, 32)
		buf[0] = byte(i + 1)
		leaves[i] = NewNodeWithValue(buf)
	}

	// Build sparse tree with mixin
	sparseTree, err := SparseTreeFromNodesWithMixin(leaves, 3, 8)
	if err != nil {
		t.Fatalf("SparseTreeFromNodesWithMixin failed: %v", err)
	}

	// Build equivalent full tree with mixin
	fullTree, err := TreeFromNodesWithMixin(leaves, 3, 8)
	if err != nil {
		t.Fatalf("TreeFromNodesWithMixin failed: %v", err)
	}

	if !bytes.Equal(sparseTree.Hash(), fullTree.Hash()) {
		t.Errorf("Sparse mixin tree hash doesn't match full mixin tree")
	}
}

// TestSparseTreeFromNodesErrors tests error cases
func TestSparseTreeFromNodesErrors(t *testing.T) {
	leaf := NewNodeWithValue(make([]byte, 32))

	// Test limit=0
	_, err := SparseTreeFromNodes([]*Node{leaf}, 0)
	if err == nil {
		t.Error("Expected error for limit=0")
	}

	// Test non-power-of-2 limit
	_, err = SparseTreeFromNodes([]*Node{leaf}, 3)
	if err == nil {
		t.Error("Expected error for non-power-of-2 limit")
	}

	// Test leaves > limit
	_, err = SparseTreeFromNodes([]*Node{leaf, leaf, leaf}, 2)
	if err == nil {
		t.Error("Expected error when leaves exceed limit")
	}
}
