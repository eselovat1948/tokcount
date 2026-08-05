# tokcount

A small Go program that estimates token counts for text files. It started as a
learning project: the whole heuristic fits in one file and can be followed line
by line. I use it to size webhook payload fixtures before shipping them
anywhere.

## How it works

- Every path you pass is walked with `filepath.WalkDir`; plain files are counted directly.
- Files are read with `bufio.Scanner` one line at a time, so nothing is loaded whole.
- Each line is split into byte classes:
  - whitespace ends the current run,
  - letters, digits and `_` grow a word run,
  - every other ASCII byte counts as one token,
  - bytes above 0x7f add three to the run, which keeps CJK text from being undercounted.
- A finished run costs `ceil(bytes / --bytes-per-token)`, and the flag defaults to 4.
- Dot files and dot directories are skipped unless you pass `--hidden`.

## Usage

```
go run . --json corpus/
```

```json
{
  "files": [
    {"path": "corpus/hook.json", "bytes": 812, "lines": 34, "tokens": 241}
  ],
  "total": {"files": 1, "bytes": 812, "lines": 34, "tokens": 241}
}
```

Drop `--json` for a table with a total row at the bottom.

## Caveats

- This is an estimate, not a tokenizer; real BPE vocabularies will disagree.
- Binary files are counted as raw bytes. There is no detection yet.
- A single line longer than 8 MiB stops the scan with an error instead of being counted.

## Tests

```
go test ./...
```

Source: https://github.com/eselovat1948/tokcount
