# Identity Bridge

Find legacy product IDs that map to more than one target ID after a migration.

**Go 1.22+** · Standard library · Graph consistency

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers a split mapping. To try your own data, send one JSON object to standard input.

```json
{"pairs":[["p1","Y"],["p1","X"],["p2","B"]]}
```

The result is written to standard output.

```json
{"p1":["X","Y"]}
```

## How it works

Each row pairs a legacy ID with its new identifier. Keep distinct target IDs per source. Sort the conflicting targets and omit clean mappings. This checks forward uniqueness only.

Read [the implementation](ambiguous.go) and [the test cases](ambiguous_test.go) together. The tests also cover an exact repeat and an incomplete pair. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Check the reverse mapping to detect unintended merges.
