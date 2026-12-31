package gen

import (
	"cmp"
	"math"
	"slices"
	"sort"

	"github.com/montanaflynn/stats"
)

// kendallCrossoverN is the smallest input at which KendallTau counts
// its pairs by sorting instead of delegating to the root package's
// quadratic loop. It comes from timing the two kernels on an idle
// hp5 (BenchmarkKendallCrossover, count=10; docs/bench/results-perf.md,
// P2). At 256 the sorted count is faster on every pair pattern
// measured: 23% on a variable against itself, the loop's best case
// (61.4 µs against 47.4 µs), 68% on the reverse, 74% on a shuffle and
// 82% on a small alphabet. At 128 it is 26% slower than the loop on
// the best case (15.7 µs against 19.8 µs) while already faster on
// the others, so the crossover lies between the two and 256 is the
// smaller power of two at which nothing is lost.
const kendallCrossoverN = 256

// KendallTau calculates Kendall's tau-b rank correlation between
// two slices of any float type, with the value, the errors and the
// treatment of ties and infinities of the root package. At and above
// kendallCrossoverN the pairs are counted in O(n log n) instead of
// the root package's n(n-1)/2 comparisons.
func KendallTau[T Float](data1, data2 []T) (T, error) {
	x, y := toF64(data1), toF64(data2)
	var f float64
	var err error
	if len(x) >= kendallCrossoverN {
		f, err = kendallTau(x, y)
	} else {
		f, err = stats.KendallTau(x, y)
	}
	if err != nil {
		var zero T
		return zero, err
	}
	return T(f), nil
}

// kendallTau is the root package's KendallTau on float64 data, with
// the four pair counts arrived at in O(n log n). The result is the
// same float64 bit for bit: the counts are exact integers, the same
// ones the double loop reaches, and the closing arithmetic is the
// root package's, expression for expression.
func kendallTau(x, y []float64) (float64, error) {
	l1, l2 := len(x), len(y)

	// The root package's checks, in its order.
	if l1 == 0 || l2 == 0 {
		return math.NaN(), stats.ErrEmptyInput
	}
	if l1 != l2 {
		return math.NaN(), stats.ErrSize
	}
	if l1 == 1 {
		return 0, stats.ErrTooFew
	}
	if hasNaN(x) || hasNaN(y) {
		return math.NaN(), nil
	}

	concordant, discordant, tiedX, tiedY := kendallCounts(x, y)
	c, d, tx, ty := float64(concordant), float64(discordant), float64(tiedX), float64(tiedY)

	// tau-b = (C - D) / sqrt((C + D + Tx) * (C + D + Ty))
	denominator := math.Sqrt((c + d + tx) * (c + d + ty))
	if denominator == 0 {
		return 0, stats.ErrZero
	}

	return (c - d) / denominator, nil
}

// kendallCounts returns the root package's four pair counts for
// data without NaNs: concordant, discordant, tied only in x and
// tied only in y, with pairs tied in both variables left out.
//
// The root package classifies a pair i < j by dx = x[i] - x[j] and
// dy = y[i] - y[j]. For finite values dx is zero, positive or
// negative exactly as x[i] equals, exceeds or is less than x[j].
// Two equal infinities differ by NaN, which is neither zero nor
// positive, so such a pair is treated as if the earlier index had
// the smaller value, in whichever variable the infinities are.
//
// Elements are ordered by x; a stretch of equal x is a run. Every
// pair of elements in different runs has differing x, and, read in
// sorted order, a negative dx there. Such a pair is discordant when
// the earlier element has the larger y, and tied in y when the two
// are equal and finite. A rank tree over the y ranks of the
// elements of the runs seen so far answers both for all the pairs
// of an element at once, and a run is added to the tree only after
// all of its elements have asked, so no pair within a run is
// counted there. Pairs within a run are tied in x: wholly, unless y
// is equal and finite (nothing, or tied in y for a run of
// infinities), except that a run of equal infinities is classified
// by index order: the pairs with y decreasing from the earlier
// index are discordant. Pairs with equal infinities in y and
// differing x also depend on index order, and are corrected last.
func kendallCounts(x, y []float64) (concordant, discordant, tiedX, tiedY int64) {
	n := len(x)

	// y ranks: equal values share a rank and larger values have
	// larger ranks, which is all the tree needs.
	sortedY := slices.Clone(y)
	slices.Sort(sortedY)
	ranks := make([]int32, n)
	for i, v := range y {
		ranks[i] = int32(sort.SearchFloat64s(sortedY, v)) + 1
	}

	// Runs of equal x, in ascending order of x.
	order := make([]int32, n)
	for i := range order {
		order[i] = int32(i)
	}
	slices.SortFunc(order, func(a, b int32) int { return cmp.Compare(x[a], x[b]) })

	tree := rankTree{counts: make([]int32, n+1), size: int32(n)}
	// A second tree for the infinite runs, made only if there is one,
	// and a buffer the width of the widest run.
	var scratch *rankTree
	var earlierEqual []int64
	var inserted, nothing int64
	for a := 0; a < n; {
		b := a + 1
		for b < n && x[order[b]] == x[order[a]] {
			b++
		}

		// Pairs with the elements of earlier runs. The tree holds
		// those alone until the second pass below has ended.
		for k := a; k < b; k++ {
			r := ranks[order[k]]
			discordant += inserted - tree.prefix(r)
			equal := tree.prefix(r) - tree.prefix(r-1)
			if !math.IsInf(y[order[k]], 0) {
				tiedY += equal
			}
			earlierEqual = append(earlierEqual, equal)
		}

		// The run's own pairs. Equal finite y counts for nothing
		// here, whatever kind of run it is; an element's equals in
		// the tree are its equals in the earlier runs plus those
		// already added from this run, and only the latter count.
		var equalFinite int64
		for k := a; k < b; k++ {
			r := ranks[order[k]]
			if !math.IsInf(y[order[k]], 0) {
				equalFinite += tree.prefix(r) - tree.prefix(r-1) - earlierEqual[k-a]
			}
			tree.add(r)
		}
		clear(earlierEqual)
		earlierEqual = earlierEqual[:0]
		inserted += int64(b - a)

		pairs := int64(b-a) * int64(b-a-1) / 2
		if math.IsInf(x[order[a]], 0) {
			// A run of equal infinities in x: by index order, y
			// decreasing from the earlier index is discordant.
			if scratch == nil {
				scratch = &rankTree{counts: make([]int32, n+1), size: int32(n)}
			}
			inv := indexInversions(x, ranks, x[order[a]], scratch)
			tiedY += equalFinite
			discordant += inv
		} else {
			tiedX += pairs - equalFinite
			nothing += equalFinite
		}

		a = b
	}

	// Equal infinities in y with differing x: discordant when x is
	// larger at the earlier index. The runs above found none of
	// these discordant.
	if hasInf(y) {
		discordant += infinityInversions(x, y, n)
	}

	// Every other pair is concordant.
	total := int64(n) * int64(n-1) / 2
	concordant = total - discordant - tiedX - tiedY - nothing
	return concordant, discordant, tiedX, tiedY
}

// indexInversions counts the pairs i < j with x[i] == x[j] == value
// and y[i] > y[j], in the order of the original indices, through a
// tree of the caller's that it leaves holding zeros.
func indexInversions(x []float64, ranks []int32, value float64, tree *rankTree) int64 {
	tree.clear()
	var inv int64
	var seen int64
	for i := range x {
		if x[i] == value {
			inv += seen - tree.prefix(ranks[i])
			tree.add(ranks[i])
			seen++
		}
	}
	return inv
}

// infinityInversions counts, for each infinity in y, the pairs
// i < j holding it with x[i] > x[j]: the discordant pairs among the
// elements of equal infinite y and differing x.
func infinityInversions(x, y []float64, n int) int64 {
	sortedX := slices.Clone(x)
	slices.Sort(sortedX)
	tree := rankTree{counts: make([]int32, n+1), size: int32(n)}
	var total int64
	for _, value := range [2]float64{math.Inf(1), math.Inf(-1)} {
		var inv int64
		var seen int64
		for i := range y {
			if y[i] == value {
				r := int32(sort.SearchFloat64s(sortedX, x[i])) + 1
				inv += seen - tree.prefix(r)
				tree.add(r)
				seen++
			}
		}
		total += inv
		tree.clear()
	}
	return total
}

func hasInf(d []float64) bool {
	for _, v := range d {
		if math.IsInf(v, 0) {
			return true
		}
	}
	return false
}

// rankTree is a Fenwick tree over ranks 1..size, counting the
// elements added so far at or below a rank.
type rankTree struct {
	counts []int32
	size   int32
}

func (t *rankTree) add(r int32) {
	for ; r <= t.size; r += r & -r {
		t.counts[r]++
	}
}

// prefix returns the number of elements added with a rank of at most r.
func (t *rankTree) prefix(r int32) int64 {
	var s int64
	for ; r > 0; r -= r & -r {
		s += int64(t.counts[r])
	}
	return s
}

func (t *rankTree) clear() {
	clear(t.counts)
}
