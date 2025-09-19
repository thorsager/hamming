package hamming

import (
	"bufio"
	"fmt"
	"hash/fnv"
	"io"
	"strings"
)

func Distance(a, b uint64) int {
	xor := a ^ b
	distance := 0
	for xor > 0 {
		xor &= (xor - 1)
		distance++
	}

	return distance
}

// Simhash generates a 64-bit Simhash fingerprint for a given reader.
// This is the core streaming implementation.
func Simhash(reader io.Reader) (uint64, error) {
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanWords)

	vector := make([]int, 64)

	h := fnv.New64a()

	for scanner.Scan() {
		h.Reset()
		h.Write(scanner.Bytes())
		hash := h.Sum64()

		for i := range 64 {
			if (hash>>uint(i))&1 == 1 {
				vector[i]++
			} else {
				vector[i]--
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return 0, err
	}

	var fingerprint uint64
	for i := range 64 {
		if vector[i] > 0 {
			fingerprint |= (1 << uint(i))
		}
	}

	return fingerprint, nil
}

// StringSimhash generates a 64-bit StringSimhash fingerprint for a given text string.
// It uses the streaming implementation internally.
func StringSimhash(text string) (uint64, error) {
	return Simhash(strings.NewReader(text))
}

// StringDistance calculates the Hamming distance between the Simhash fingerprints of two texts.
func StringDistance(a, b string) (int, error) {
	// Generate the Simhash for each string.
	hashA, err := StringSimhash(a)
	if err != nil {
		return 0, fmt.Errorf("failed to hash string a: %w", err)
	}
	hashB, err := StringSimhash(b)
	if err != nil {
		return 0, fmt.Errorf("failed to hash string b: %w", err)
	}

	// Use the new Distance function to compare the uint64 hashes.
	return Distance(hashA, hashB), nil
}
