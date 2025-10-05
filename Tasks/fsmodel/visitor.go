package fsmodel

type Visitor interface {
	VisitFile(f *FileNode) error
	VisitDir(d *DirNode) error
}
