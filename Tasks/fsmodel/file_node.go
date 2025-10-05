package fsmodel

type FileNode struct {
	name string
	path string
	size int64
}

func NewFileNode(name, path string, size int64) *FileNode {
	return &FileNode{name, path, size}
}

func (f *FileNode) Name() string           { return f.name }
func (f *FileNode) Path() string           { return f.path }
func (f *FileNode) Size() int64            { return f.size }
func (f *FileNode) Accept(v Visitor) error { return v.VisitFile(f) }
