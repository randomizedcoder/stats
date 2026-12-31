package gen

// kendallTauFast exposes kendallTau to the external oracle tests at
// every size, below the crossover included. It exists only in the
// test build and is not API.
// KendallTauFastForOracle is exported for the external test package only.
func KendallTauFastForOracle(x, y []float64) (float64, error) { return kendallTau(x, y) }

// KendallCrossoverNForTest reports the crossover to the external tests.
func KendallCrossoverNForTest() int { return kendallCrossoverN }
