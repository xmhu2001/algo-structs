package skiplist

import (
	"math/rand"
	"testing"
	"time"
)

func TestSkipList(t *testing.T) {
	rand.Seed(time.Now().UnixNano())

	sl := NewSkipList()

	valuesToInsert := []int{3, 6, 7, 9, 12, 19, 17, 26, 21, 25}
	valuesToNotFind := []int{0, 5, 10, 30}

	t.Run("InsertAndSearch", func(t *testing.T) {
		for _, v := range valuesToInsert {
			sl.Insert(v)
		}

		for _, v := range valuesToInsert {
			if !sl.Search(v) {
				t.Errorf("Search failed: expected to find %d, but did not.", v)
			}
		}

		for _, v := range valuesToNotFind {
			if sl.Search(v) {
				t.Errorf("Search failed: did not expect to find %d, but did.", v)
			}
		}
	})

	t.Run("Delete", func(t *testing.T) {
		valuesToDelete := []int{7, 12, 99}
		remainingValues := []int{3, 6, 9, 19, 17, 26, 21, 25}

		for _, v := range valuesToDelete {
			sl.Delete(v)
		}

		for _, v := range valuesToDelete {
			if v != 99 && sl.Search(v) {
				t.Errorf("Delete failed: expected %d to be deleted, but it was found.", v)
			}
		}

		for _, v := range remainingValues {
			if !sl.Search(v) {
				t.Errorf("Delete failed: expected to find %d, but it was not found after deletion.", v)
			}
		}
	})

	t.Run("ClearAndLevelReduction", func(t *testing.T) {
		freshSL := NewSkipList()
		items := []int{10, 20, 30, 40, 50}
		for _, item := range items {
			freshSL.Insert(item)
		}

		if !freshSL.Search(30) {
			t.Fatal("Setup for ClearAndLevelReduction failed: 30 should be in the list.")
		}

		for _, item := range items {
			freshSL.Delete(item)
		}

		for _, item := range items {
			if freshSL.Search(item) {
				t.Errorf("Clear failed: %d should have been deleted, but was found.", item)
			}
		}

		if freshSL.level != 1 {
			t.Errorf("Level reduction failed: expected level 1 after clearing, but got %d.", freshSL.level)
		}

		if freshSL.head.next != nil {
			t.Error("Clear failed: head.next should be nil after all elements are deleted.")
		}
	})
}
