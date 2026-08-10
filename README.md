# wcgo

`wcgo` is a small Go command that reports the most frequent words in a text file. Tokenisation is case-insensitive: runs of Unicode letters and digits form words, and all other characters act as separators. Ties are ordered alphabetically so repeated runs produce identical output.

## Quick start

```sh
git clone https://github.com/imka-ytkin/wcgo.git
cd wcgo
go run . corpus.txt --top 10
```

## Usage

```
wcgo [options] FILE
```

The file argument may appear before or after the options.

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--top N` | `10` | Print at most N rows, ordered by descending count then word. |
| `--min-length N` | `0` | Ignore tokens shorter than N Unicode characters. |
| `-h`, `--help` | | Print usage and exit with status 0. |

Options accept both `--top 5` and `--top=5` forms. No environment variables are read.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Success, or help text printed. |
| `1` | Input file could not be opened or read. |
| `2` | Invalid arguments, including a missing file or non-integer option value. |

## Example

Input:

```
The quick fox; the quick dog. A fox!
```

Command:

```sh
go run . sample.txt --top 3
```

Output:

```
2	fox
2	quick
2	the
```

## Method

Each line is scanned in turn. `SplitWords` lowercases letters with `unicode.ToLower`, discards punctuation, and keeps digit runs as words. Counts are accumulated in a map; `TopWords` converts the map to a slice and sorts by count descending and then by word ascending. The default limit is ten.

## Tests

```sh
go test ./...
gofmt -l .
go vet ./...
```

The test suite covers token boundaries, minimum-length filtering, ranking ties, flag parsing, help output, and file errors.
