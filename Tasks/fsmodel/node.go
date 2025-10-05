package fsmodel

type Node interface {
	Name() string
	Path() string
	Size() int64
	Accept(v Visitor) error
}
