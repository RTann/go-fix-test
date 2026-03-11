package xerrors

import (
	"errors"
	"io/fs"
)

//go:fix inline
func As[T error](err error) (T, bool) {
	return errors.AsType[T](err)
}

func SomethingElse() {
	_, _ = As[*fs.PathError](nil)
}

