package kringler

import (
	"reflect"
	"slices"
	"testing"
)

func TestShuffle(t *testing.T) {
	kringler := NewFromList(KringlersList)

	// Note to self: Setting this too high will increase the likelihood of a false positive
	//
	// Setting it too low will also increase the likelihood of a false positive
	numberOfShuffles := 5

	shuffledSlices := make([][]string, numberOfShuffles)

	for index := range numberOfShuffles {
		shuffledSlices[index] = kringler.ShuffleKringlers()
	}

	// Go through the shuffled slices and make sure each one is unique
	for index, slice := range shuffledSlices {
		t.Log("Shuffle:\t", index, "\t", slice)
		for innerIndex, innerSlice := range shuffledSlices {
			if index == innerIndex {
				continue
			}
			if reflect.DeepEqual(slice, innerSlice) {
				t.Error("ShuffleKringlers() is potentially not shuffling the kringlers list")
			}
		}
	}
}

func TestShuffleIsPermutation(t *testing.T) {
	input := []string{"Alice", "Bob", "Carol", "Dave", "Eve", "Frank"}
	kringler := NewFromList(slices.Clone(input))

	shuffled := kringler.ShuffleKringlers()

	want := slices.Clone(input)
	got := slices.Clone(shuffled)
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("ShuffleKringlers() = %v, which is not a permutation of %v", shuffled, input)
	}

	// The returned slice must be a copy, not an alias of the internal list.
	if len(shuffled) > 0 && &shuffled[0] == &kringler.Kringlers[0] {
		t.Error("ShuffleKringlers() returned a slice aliasing the internal list")
	}
}
