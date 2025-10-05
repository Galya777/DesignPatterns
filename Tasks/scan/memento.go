package scan

type Memento struct {
	LastFile string
	Bytes    int64
}

type ScanState struct {
	currentFile string
	bytesRead   int64
}

func (s *ScanState) Save() *Memento {
	return &Memento{s.currentFile, s.bytesRead}
}

func (s *ScanState) Restore(m *Memento) {
	s.currentFile = m.LastFile
	s.bytesRead = m.Bytes
}
