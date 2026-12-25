# galben-poas-pow

Implements proof-of-work calculations and checks for Galben consensus.

This repository is an internal Go module of the Galben node (`galben.org/node/internal/poas/pow`).

## Features

- Difficulty and target calculation
- Target bounds and hash range checks
- Proof-of-work verification

## Requirements

- Go 1.27.4 or later, as specified in `go.mod`.
- The related Galben modules in sibling directories, using the shared Go workspace.

## Testing

Run from this repository directory:

```sh
go test ./...
```

## License

Released into the public domain under the Unlicense. See [LICENSE](LICENSE) for details.
