# tokcount-cli

Token counting for local text corpora using a byte-class heuristic. It is meant for quick relative sizing, not model-accurate tokenization.

## What it does

- Walks a directory recursively and counts regular files.
- Splits each file into runs of whitespace, word bytes, number bytes, punctuation, and non-ASCII bytes.
- Reports token count, line count, and byte count per file.
- Sorts file rows by relative path for stable output.
- Emits either a tab-separated table or JSON with `--json`.

## Usage

```sh
go run . corpus/ --json
```

Text mode prints one row per file:

```text
docs/intro.md  128  9  612
total          128  9  612
```

JSON mode returns a report with `root`, `files`, and `totals`.

## Edge cases

- Empty files count as zero tokens and zero lines.
- A file without a trailing newline still counts its final line.
- Whitespace runs never become tokens.
- Non-ASCII bytes are grouped as one `other` class unless split by ASCII punctuation or whitespace.
- Symlinks and special files are skipped.

## Caveats

This is a byte-class heuristic. It does not match BPE, SentencePiece, or any vendor tokenizer. Use it for ranking and rough budgets only.

## Tests

```sh
go test ./...
```
