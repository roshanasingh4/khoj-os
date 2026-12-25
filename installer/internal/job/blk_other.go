//go:build !linux

package job

import (
	"errors"
	"os"
)

func rereadPartitions(*os.File) error { return errors.New("only on Linux") }
func clearImmutable(string) error     { return errors.New("only on Linux") }
