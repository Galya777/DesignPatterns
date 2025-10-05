package fsmodel

type DirNode struct {
	name     string
	path     string
	children []Node
	size     int64
}

func NewDirNode(name, path string) *DirNode {
	return &DirNode{name, path, nil, 0}
}

func (d *DirNode) AddChild(n Node) {
	d.children = append(d.children, n)
	d.size += n.Size()
}

func (d *DirNode) Children() []Node       { return d.children }
func (d *DirNode) Name() string           { return d.name }
func (d *DirNode) Path() string           { return d.path }
func (d *DirNode) Size() int64            { return d.size }
func (d *DirNode) Accept(v Visitor) error { return v.VisitDir(d) }
