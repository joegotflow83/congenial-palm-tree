# congenial-palm-tree

A throwaway public repository for testing morch against GitHub with branch
protection. Nothing here matters.

- `tally` counts lines, words and bytes, and finds the most frequent words.
- `cmd/tally` is a small `wc`-like command: `go run ./cmd/tally [-top n] [-min n] [file ...]`.
  With `-min n`, `-top` leaves out words shorter than `n` characters, counted
  after punctuation at either end is dropped; the default, 0, keeps every word.
- CI (`.github/workflows/ci.yml`) has two jobs:
  - `test` checks formatting, then runs `go vet` and `go test`.
  - `gate` fails while a file named `.ci-fail` is in the tree, so a test can
    turn a branch red and green again with one commit.
Stage 2 change A.

Stage 2 external-check probe.
