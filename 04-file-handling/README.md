# 04 · File Handling

Read, write, stream, and safely replace files. Most bugs here come from ignored
errors and unclosed resources.

## Checklist

- [ ] `os.ReadFile` and `os.WriteFile`
- [ ] `os.Open`, `defer file.Close()`, and close errors
- [ ] `bufio.Scanner` with a larger buffer
- [ ] `encoding/csv` reader and writer
- [ ] JSON encoding/decoding, including JSONL
- [ ] `io.Reader` / `io.Writer` interfaces
- [ ] `filepath` for portable paths
- [ ] File permissions
- [ ] Atomic writes with temp file + rename

## Practice

1. Read a text file line by line and count words.
2. Convert a CSV file to JSONL.
3. Copy a file with a buffered loop and verify the byte count.
4. Write a config atomically and confirm no temp file is left behind.
5. Walk a directory and list files by extension.

## Project idea

Build a log analyzer that reads a log file, counts levels (`INFO`, `WARN`,
`ERROR`), and writes a JSON summary.

## Notes

<!-- Which error did I almost ignore? What happened with CRLF? -->

_Not started yet._