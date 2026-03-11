package example

import (
	"io/fs"

	"github.com/RTann/go-fix-test/xerrors"
)

func AsPathError(err error) (*fs.PathError, bool) {
	return xerrors.As[*fs.PathError](err)
}

