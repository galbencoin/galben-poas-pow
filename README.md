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

## Flow

A block is checked twice, because the fees are only known once the body has arrived:

```text
header received -> Parameters.Bounds(height, maximum fees) -> CheckRange
body received   -> total fees -> Parameters.Verify -> Target -> CheckRange
```

The first check rejects invalid headers before downloading a body. The second one is final.

## Ports and adapters

The module has no interfaces and keeps no state. It imports only `galben-monetary`, for the fee amount.

| Consumer | Uses |
| --- | --- |
| `galben-protocol` | `Parameters`, as `protocol.Consensus` in the network configuration |
| `galben-block` | `Bounds`, `CheckRange` and `Verify` |
| `galben-chain` | Constants used to measure work |
| `galben-node` | `ErrTarget`, to classify the solutions of a miner |

`galben-miner` implements the hash search in Rust and OpenCL. It receives the target in each job and does not calculate it.

## Example

Save this as `example_test.go` in this directory and run `go test -run Example`.

```go
package pow_test

import (
	"fmt"

	"galben.org/node/internal/monetary"
	"galben.org/node/internal/poas/pow"
)

func Example() {
	params := pow.Parameters{BaseDifficulty: 1_000, DifficultyGrowthInterval: 105_120}
	fees, _ := monetary.ParseGLB("1")

	free, _ := params.Difficulty(105_120, monetary.Amount{})
	paid, _ := params.Difficulty(105_120, fees)
	fmt.Println(free.FloatString(0), paid.FloatString(0))

	target, _ := params.Target(105_120, fees)
	var hash [pow.HashSize]byte // An all-zero hash is below any target.
	fmt.Println(params.Verify(105_120, fees, hash, target))
	// Output:
	// 2000 2100
	// <nil>
}
```

## Requirements

- Go 1.27.4 or later, as specified in `go.mod`.
- The `galben-monetary` module version pinned in `go.mod`, from the module cache or a configured proxy, or its sibling checkout in a local Go workspace.

## Build

This is a library, so `go build` only checks that it compiles:

```sh
go build ./...
```

## Testing

Run from this repository directory:

```sh
go test ./...
```

The tests use fixed logarithm and target vectors, including the largest uint64 height.

## License

Released into the public domain under the Unlicense. See [LICENSE](LICENSE) for details.
