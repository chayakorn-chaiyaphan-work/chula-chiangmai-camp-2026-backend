package buddy

import (
	"testing"

	"github.com/google/uuid"
)

func TestPartitionEven(t *testing.T) {
	groups := partition(makeUUIDs(6))
	assertGroupSizes(t, groups, []int{2, 2, 2})
	assertUnique(t, groups, 6)
}

func TestPartitionOddUsesTrio(t *testing.T) {
	groups := partition(makeUUIDs(7))
	assertGroupSizes(t, groups, []int{2, 2, 3})
	assertUnique(t, groups, 7)
}

func TestPartitionThree(t *testing.T) {
	groups := partition(makeUUIDs(3))
	assertGroupSizes(t, groups, []int{3})
	assertUnique(t, groups, 3)
}

func makeUUIDs(count int) []uuid.UUID {
	values := make([]uuid.UUID, count)
	for i := range values {
		values[i] = uuid.New()
	}
	return values
}

func assertGroupSizes(t *testing.T, groups [][]uuid.UUID, sizes []int) {
	t.Helper()
	if len(groups) != len(sizes) {
		t.Fatalf("len(groups) = %d, want %d", len(groups), len(sizes))
	}
	for index := range groups {
		if len(groups[index]) != sizes[index] {
			t.Fatalf("group %d size = %d, want %d", index, len(groups[index]), sizes[index])
		}
	}
}

func assertUnique(t *testing.T, groups [][]uuid.UUID, expected int) {
	t.Helper()
	seen := make(map[uuid.UUID]struct{}, expected)
	for _, group := range groups {
		for _, id := range group {
			if _, exists := seen[id]; exists {
				t.Fatalf("duplicate user %s", id)
			}
			seen[id] = struct{}{}
		}
	}
	if len(seen) != expected {
		t.Fatalf("unique users = %d, want %d", len(seen), expected)
	}
}
