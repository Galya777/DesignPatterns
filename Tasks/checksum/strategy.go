package checksum

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"hash"
	"io"
)

type ChecksumCalculator interface {
	Calculate(r io.Reader) (string, error)
	Name() string
}

type hashStrategy struct {
	h hash.Hash
	n string
}

func newHashStrategy(h hash.Hash, name string) *hashStrategy {
	return &hashStrategy{h, name}
}

func (hs *hashStrategy) Calculate(r io.Reader) (string, error) {
	hs.h.Reset()
	if _, err := io.Copy(hs.h, r); err != nil {
		return "", err
	}
	return hex.EncodeToString(hs.h.Sum(nil)), nil
}
func (hs *hashStrategy) Name() string { return hs.n }

func NewMD5() ChecksumCalculator    { return newHashStrategy(md5.New(), "MD5") }
func NewSHA256() ChecksumCalculator { return newHashStrategy(sha256.New(), "SHA256") }
