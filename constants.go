package pow

// Proof-of-work parameters and fixed-point precision. Except for the two
// values also present in Parameters, they are the same on every network.
const (
	// Base difficulty for functional testing. Calibrate before launch.
	BaseDifficulty = 1_000

	// Number of blocks required to double the initial base difficulty.
	DifficultyGrowthInterval = 105_120

	// Relative difficulty increase per minimum fee unit (5% per GLB).
	FeeRateNumerator   = 1
	FeeRateDenominator = 2_000_000_000

	// Maximum difficulty multiplier relative to height difficulty.
	MaxBlockWorkMultiplier = 2

	// Fractional precision for individual and cumulative work.
	WorkPrecisionBits = 64

	// Fractional precision for the base-2 logarithm.
	LogPrecisionBits = 64

	// Internal fractional precision for logarithm calculations.
	LogInternalPrecisionBits = 128

	// Fixed-point scaling factor for logarithm calculations.
	Scale = 1 << LogInternalPrecisionBits

	// SHA3-512 hash size in bits and bytes.
	HashBits = 512
	HashSize = HashBits / 8
)
