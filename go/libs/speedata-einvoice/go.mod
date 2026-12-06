module github.com/ritoon/invoice-bench/go/libs/speedata-einvoice

go 1.26.0

require (
	github.com/ritoon/invoice-bench/go/harness v0.0.0
	github.com/speedata/einvoice v0.1.1
	github.com/speedata/pdfdisassembler v0.0.9
)

require (
	github.com/andybalholm/brotli v1.2.7 // indirect
	github.com/beevik/etree v1.8.1 // indirect
	github.com/shopspring/decimal v1.6.0 // indirect
	github.com/speedata/cxpath v0.0.15 // indirect
	github.com/speedata/goxml v1.0.12 // indirect
	github.com/speedata/goxpath v1.0.23 // indirect
	golang.org/x/net v0.58.0 // indirect
	golang.org/x/text v0.41.0 // indirect
)

replace github.com/ritoon/invoice-bench/go/harness => ../../harness
