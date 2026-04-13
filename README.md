# aruco is a package to generate aruco codes

## Overview

This [package](https://zappem.net/pub/graphics/aruco/) creates 7x7
arrays of boolean values that capture the Aruco codes for 0 to
1023. The provided tool `examples/generate.go` generates the aruco
mark for the provided `--code`.

## How to use

```
$ git clone https://github.com/tinkerator/aruco.git
$ cd aruco
$ go run examples/gencode.go --code 137
code 137 (turned=0):
.......
.#.....
..#..#.
.#.....
..#..#.
.#.###.
.......
decoded to ans=137 (turns=0): <nil>
```

- `#` is a white dot, `.` is a black dot.

## TODO

- Generate svg images of these codes.
- Independently validate this package works. Likely with gocv.

## License info

The `aruco` package is distributed with the same BSD 3-clause
[license](LICENSE) as that used by
[golang](https://golang.org/LICENSE) itself.

## Reporting bugs

This is a hobby project, so I can't guarantee a fix, but do use the
[github `aruco` bug
tracker](https://github.com/tinkerator/aruco/issues).
