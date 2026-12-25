package job

import (
	"os"
	"syscall"
	"unsafe"
)

const (
	blkrrpart     = 0x125F     // BLKRRPART: re-read the partition table
	fsIocGetflags = 0x80086601 // FS_IOC_GETFLAGS
	fsIocSetflags = 0x40086602 // FS_IOC_SETFLAGS
	fsImmutableFl = 0x10
)

func rereadPartitions(f *os.File) error {
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), blkrrpart, 0); e != 0 {
		return e
	}
	return nil
}

func clearImmutable(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var flags int32
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), fsIocGetflags, uintptr(unsafe.Pointer(&flags))); e != 0 {
		if e == syscall.ENOTTY || e == syscall.EOPNOTSUPP {
			return nil // a file system without inode flags (tests); efivarfs has them
		}
		return e
	}
	if flags&fsImmutableFl == 0 {
		return nil
	}
	flags &^= fsImmutableFl
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), fsIocSetflags, uintptr(unsafe.Pointer(&flags))); e != 0 {
		return e
	}
	return nil
}
