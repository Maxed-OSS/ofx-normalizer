package normalize

// Parser is implemented by each format parser in this module. It lets callers
// treat OFX and CSV parsing uniformly.
type Parser interface {
	Parse(content string) (*Statement, error)
}
