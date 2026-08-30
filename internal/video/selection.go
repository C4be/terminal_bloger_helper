package video

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// ParseSelection parses all, comma-separated indexes and inclusive ranges.
// Returned indexes are zero-based, unique and sorted.
func ParseSelection(value string, count int) ([]int, error) {
	if count <= 0 {
		return nil, fmt.Errorf("cannot select from an empty file list")
	}
	value = strings.TrimSpace(strings.ToLower(value))
	if value == "" || value == "all" {
		result := make([]int, count)
		for index := range result {
			result[index] = index
		}
		return result, nil
	}
	selected := make(map[int]struct{})
	for _, part := range strings.Split(value, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, fmt.Errorf("empty selection item")
		}
		if strings.Contains(part, "-") {
			bounds := strings.Split(part, "-")
			if len(bounds) != 2 {
				return nil, fmt.Errorf("invalid range %q", part)
			}
			start, startErr := strconv.Atoi(strings.TrimSpace(bounds[0]))
			end, endErr := strconv.Atoi(strings.TrimSpace(bounds[1]))
			if startErr != nil || endErr != nil || start > end {
				return nil, fmt.Errorf("invalid range %q", part)
			}
			if start < 1 || end > count {
				return nil, fmt.Errorf("range %q is outside 1-%d", part, count)
			}
			for index := start; index <= end; index++ {
				selected[index-1] = struct{}{}
			}
			continue
		}
		index, err := strconv.Atoi(part)
		if err != nil || index < 1 || index > count {
			return nil, fmt.Errorf("selection %q is outside 1-%d", part, count)
		}
		selected[index-1] = struct{}{}
	}
	result := make([]int, 0, len(selected))
	for index := range selected {
		result = append(result, index)
	}
	sort.Ints(result)
	return result, nil
}
