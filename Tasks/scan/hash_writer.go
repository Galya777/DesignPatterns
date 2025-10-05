package scan

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type HashStreamWriter struct {
	calc checksum.ChecksumCalculator
	out  io.Writer
	Observable
}

func NewHashStreamWriter(calc checksum.ChecksumCalculator, out io.Writer) *HashStreamWriter {
	return &HashStreamWriter{calc: calc, out: out}
}

func (h *HashStreamWriter) VisitFile(f *fsmodel.FileNode) error {
	h.Notify(fmt.Sprintf("Processing %s...", f.Path()))
	file, err := os.Open(f.Path())
	if err != nil {
		return err
	}
	defer file.Close()
	hash, err := h.calc.Calculate(file)
	if err != nil {
		return err
	}
	fmt.Fprintf(h.out, "%s %s\n", hash, filepath.ToSlash(f.Path()))
	return nil
}

func (h *HashStreamWriter) VisitDir(d *fsmodel.DirNode) error {
	for _, child := range d.Children() {
		if err := child.Accept(h); err != nil {
			return err
		}
	}
	return nil
}
