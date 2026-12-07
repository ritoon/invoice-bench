module github.com/ritoon/invoice-bench/go/libs/wudi-pdfkit

go 1.26

require (
	github.com/ritoon/invoice-bench/go/harness v0.0.0
	github.com/wudi/pdfkit v0.0.1
)

require golang.org/x/image v0.33.0 // indirect

replace github.com/ritoon/invoice-bench/go/harness => ../../harness
