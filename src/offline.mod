module corpodex

go 1.27.4

require (
	golang.org/x/crypto v0.59.0
	modernc.org/sqlite v1.63.0
)

require (
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	golang.org/x/sys v0.50.0 // indirect
	modernc.org/libc v1.80.1 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
)

replace github.com/remyoudompheng/bigfft => ../../deps/bigfft-24d4a6f8daece64d3c9a7660d4ee0974c4e31021

replace golang.org/x/crypto => ../../deps/crypto-0.59.0

replace github.com/dustin/go-humanize => ../../deps/go-humanize-1.1.0

replace github.com/mattn/go-isatty => ../../deps/go-isatty-0.0.24

replace github.com/ncruces/go-strftime => ../../deps/go-strftime-1.1.0

replace modernc.org/libc => ../../deps/libc-v1.80.1

replace modernc.org/mathutil => ../../deps/mathutil-v1.7.1

replace modernc.org/memory => ../../deps/memory-v1.12.1

replace modernc.org/sqlite => ../../deps/sqlite-v1.63.0

replace golang.org/x/sys => ../../deps/sys-0.50.0

replace github.com/google/uuid => ../../deps/uuid-1.6.0
