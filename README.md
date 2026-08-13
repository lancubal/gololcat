# go-lolcat

A Go implementation of `lolcat` to output rainbow-colored text in your terminal.

## Features

- Reads from standard input (`stdin`) or from files passed as arguments.
- Colors text output with a smooth rainbow effect using RGB ANSI escape codes.

## Requirements

- [Go](https://go.dev/) (1.18 or higher)

---

## Acknowledgements

This project was developed based on the article [Build a lolcat clone in Go](https://flaviocopes.com/go-tutorial-lolcat/) by Flavio Copes.

The rainbow color sequence is generated using the `rgb()` function, based on the implementation in the original Ruby source code of [busyloop/lolcat](https://github.com/busyloop/lolcat/blob/master/lib/lolcat/lol.rb).
