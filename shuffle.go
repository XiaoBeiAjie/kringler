package kringler

import "math/rand/v2"

// ShuffleKringlers shuffles the kringlers list in place using an unbiased
// Fisher–Yates shuffle (via math/rand/v2's rand.Shuffle), and returns a copy of
// the now-shuffled list.
//
// The top-level math/rand/v2 generator is automatically seeded, so no manual
// seeding is required.
func (k *Kringler) ShuffleKringlers() []string {
	rand.Shuffle(len(k.Kringlers), func(i, j int) {
		k.Kringlers[i], k.Kringlers[j] = k.Kringlers[j], k.Kringlers[i]
	})
	out := make([]string, len(k.Kringlers))
	copy(out, k.Kringlers)
	return out
}
