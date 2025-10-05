package fsmodel

import (
	"io/fs"
	"os"
	"path/filepath"
)

type DirBuilder struct {
	followSymlinks bool
	visited        map[string]bool
}

func NewDirBuilder(follow bool) *DirBuilder {
	return &DirBuilder{follow, make(map[string]bool)}
}

func (b *DirBuilder) Build(root string) (*DirNode, error) {
	info, err := os.Lstat(root)
	if err != nil {
		return nil, err
	}
	node := NewDirNode(info.Name(), root)
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type().IsRegular() {
			fi, _ := d.Info()
			node.AddChild(NewFileNode(d.Name(), path, fi.Size()))
		}
		return nil
	})
	return node, err
}
