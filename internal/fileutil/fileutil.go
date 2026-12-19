package fileutil

import (
	"io"
	"os"
	"path/filepath"
)

func Copy(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}

func CreateTemp(targetPath string) (*os.File, error) {
	return os.CreateTemp(filepath.Dir(targetPath), ".repx-tmp-*")
}
