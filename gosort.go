// MohammedSiyas ChittakathuKannankalil 251ADB014
// Resources used: Tour of Go, DE0917 Lectures, AI (ChatGPT) -https://chatgpt.com/share/6b1ff7cf-643c-83eb-bf31-7a902b664787

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "MohammedSiyas"
	StudentSurname = "ChittakathuKannankalil"
	StudentID      = "251ADB014"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}
	k := int(math.Ceil(math.Sqrt(float64(n))))
	// Integer check in case float64 rounding is off near exact squares
	for k*k < n {
		k++
	}
	for (k-1)*(k-1) >= n {
		k--
	}
	if k < 4 {
		return 4
	}
	return k
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	if k <= 0 {
		return nil
	}
	chunks := make([][]int, k)
	n := len(nums)
	base := n / k
	rem := n % k

	start := 0
	for i := 0; i < k; i++ {
		size := base
		if i < rem {
			size++
		}
		end := start + size
		if start == end {
			chunks[i] = []int{}
		} else {
			// 3-index slice caps capacity at end so chunks cannot spill into neighbors
			chunks[i] = nums[start:end:end]
		}
		start = end
	}
	return chunks
}
func MergeTwo(a, b []int) []int {
	res := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			res = append(res, a[i])
			i++
		} else {
			res = append(res, b[j])
			j++
		}
	}
	for i < len(a) {
		res = append(res, a[i])
		i++
	}
	for j < len(b) {
		res = append(res, b[j])
		j++
	}
	return res
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
// AI (ChatGPT): prompt "merging chunks in pairs recursively vs loop for large inputs"
// merging halves recursively avoids re-copying a growing slice on every chunk
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return nil
	}
	if len(chunks) == 1 {
		res := make([]int, len(chunks[0]))
		copy(res, chunks[0])
		return res
	}
	mid := len(chunks) / 2
	return MergeTwo(MergeAll(chunks[:mid]), MergeAll(chunks[mid:]))
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
// AI (ChatGPT): prompt "how to wait for multiple goroutines with sync.WaitGroup"
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1)
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}
	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	cp := make([]int, len(nums))
	copy(cp, nums)
	k := ChunkCount(len(cp))
	chunks := SplitChunks(cp, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
// AI (ChatGPT): prompt "skipping blank lines in scanner or split while keeping accurate line count"
func ParseNumbers(text string) ([]int, error) {
	lines := strings.Split(text, "\n")
	var nums []int
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
