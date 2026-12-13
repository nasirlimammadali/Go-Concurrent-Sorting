// Mammadali Nasirli 251ADB068
// Resources used: ChatGPT (OpenAI), this conversation.
// AI assistance: implementation and explanations of Go slices,
// goroutines, sync.WaitGroup, merging and string parsing.

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details.
const (
	StudentName    = "Mammadali"
	StudentSurname = "Nasirli"
	StudentID      = "251ADB068"
)

// ChunkCount returns how many chunks n numbers are split into.
// AI: assisted with the integer square-root calculation.
func ChunkCount(n int) int {
	count := 1

	for count < n/count || (count == n/count && n%count != 0) {
		count++
	}

	if count < 4 {
		return 4
	}

	return count
}

// SplitChunks splits nums into exactly k chunks.
// AI: assisted with balanced slice distribution.
func SplitChunks(nums []int, k int) [][]int {
	if k <= 0 {
		return nil
	}

	chunks := make([][]int, k)

	baseSize := len(nums) / k
	remainder := len(nums) % k

	start := 0

	for i := 0; i < k; i++ {
		size := baseSize

		if i < remainder {
			size++
		}

		end := start + size

		chunks[i] = append([]int{}, nums[start:end]...)

		start = end
	}

	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.
// AI: assisted with the two-pointer merge algorithm.
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))

	i := 0
	j := 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}

	result = append(result, a[i:]...)
	result = append(result, b[j:]...)

	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.
// AI: assisted with repeated pairwise merging.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}

	result := chunks[0]

	for i := 1; i < len(chunks); i++ {
		result = MergeTwo(result, chunks[i])
	}

	return result
}

// SortChunks sorts every chunk in its own goroutine.
// AI: assisted with goroutine synchronization using WaitGroup.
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

// ConcurrentSort sorts numbers using concurrent chunk sorting.
// AI: assisted with combining chunking, goroutines and merging.
func ConcurrentSort(nums []int) []int {
	k := ChunkCount(len(nums))

	chunks := SplitChunks(nums, k)

	SortChunks(chunks, SortChunk)

	return MergeAll(chunks)
}

// ParseNumbers reads integers from text, one per line.
// AI: assisted with whitespace handling and error reporting.
func ParseNumbers(text string) ([]int, error) {
	lines := strings.Split(text, "\n")

	numbers := make([]int, 0)

	for i, line := range lines {
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		number, err := strconv.Atoi(line)

		if err != nil {
			return nil, fmt.Errorf(
				"line %d: invalid integer %q",
				i+1,
				line,
			)
		}

		numbers = append(numbers, number)
	}

	return numbers, nil
}
