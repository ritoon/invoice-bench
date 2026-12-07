module github.com/ritoon/invoice-bench/go/libs/seehuhn-go-pdf

go 1.27.2

require (
	github.com/ritoon/invoice-bench/go/harness v0.0.0
	seehuhn.de/go/pdf v0.8.0
)

require (
	github.com/xdg-go/stringprep v1.0.4 // indirect
	golang.org/x/text v0.40.0 // indirect
	seehuhn.de/go/geom v0.8.0 // indirect
	seehuhn.de/go/icc v0.8.0 // indirect
	seehuhn.de/go/membudget v0.8.0 // indirect
	seehuhn.de/go/postscript v0.8.0 // indirect
	seehuhn.de/go/sfnt v0.8.0 // indirect
	seehuhn.de/go/xmp v0.8.0 // indirect
)

replace github.com/ritoon/invoice-bench/go/harness => ../../harness
