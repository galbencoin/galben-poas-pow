# galben-poas-pow

Implements proof-of-work calculations and checks for Galben consensus.

This repository is an internal Go module of the Galben node (`galben.org/node/internal/poas/pow`).

## Features

- Difficulty and target calculation
- Target bounds and hash range checks
- Proof-of-work verification

## Difficulty

The difficulty depends only on the block height and its total fees:

```text
heightDifficulty = baseDifficulty * (1 + log2(1 + height / growthInterval))
difficulty       = heightDifficulty * (1 + totalFees / 2,000,000,000)
target           = floor(2^512 / difficulty)
```

Fees are in minimum units, so each GLB in fees adds 5%. The fee factor cannot exceed 2. A block is valid when its SHA3-512 hash, read as an unsigned big-endian integer, is strictly below the target.

All calculations use exact integers and ratios. The logarithm has 64 fractional bits and uses 128 bits internally. `BlockWork` in `galben-chain` uses the same package constants to measure work.

## Parameters

| Constant | Default | Meaning |
| --- | ---: | --- |
| `BaseDifficulty` | 1,000 | Functional testing value. Calibrate it before a production launch. |
| `DifficultyGrowthInterval` | 105,120 | Height at which the initial difficulty doubles |

`Parameters` carries both values for one network. `BaseDifficulty` must be greater than 1 and `DifficultyGrowthInterval` must be positive.

| Method or function | Purpose |
| --- | --- |
| `Parameters.Difficulty` | Exact difficulty ratio before rounding the target |
| `Parameters.Target` | 64-byte target for a height and fee total |
| `Parameters.Bounds` | Lowest and highest targets for a height, given a fee limit |
| `Parameters.Verify` | Checks the exact target and the hash |
| `CheckRange` | Checks a hash and a declared target against bounds |
| `Logarithm` | Fixed-point base-2 logarithm |

`Difficulty` and `Target` reject height zero, because the genesis block has no proof of work. Invalid inputs return `ErrTarget`.

## Requirements

- Go 1.27.4 or later, as specified in `go.mod`.
- The `galben-monetary` module version pinned in `go.mod`, from the module cache or a configured proxy, or its sibling checkout in a local Go workspace.

## Testing

Run from this repository directory:

```sh
go test ./...
```

The tests use fixed logarithm and target vectors, including the largest uint64 height.

## License

Released into the public domain under the Unlicense. See [LICENSE](LICENSE) for details.
