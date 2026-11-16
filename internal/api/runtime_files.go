package api

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path"
	"syscall"
	"time"

	"github.com/gabrielpgava/newempire-server-control/internal/files"
	"github.com/gabrielpgava/newempire-server-control/internal/model"
)

func atomicBinary(ctx context.Context, source *os.Root, from string, dest *os.Root, to string, max int64) error {
	if err := files.ValidatePath(to); err != nil {
		return err
	}
	in, err := files.OpenRegular(source, from)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := dest.MkdirAll(path.Dir(to), 0770); err != nil {
		return err
	}
	old, statErr := files.Check(dest, to)
	if statErr != nil && !errors.Is(statErr, fs.ErrNotExist) {
		return statErr
	}
	if statErr == nil && !old.Mode().IsRegular() {
		return files.ErrUnsafeType
	}
	tmp := path.Join(path.Dir(to), ".nesc-runtime-"+model.NewID())
	out, err := dest.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer dest.Remove(tmp)
	_, err = files.Copy(ctx, out, in, max, nil)
	if err == nil && statErr == nil {
		if stat, ok := old.Sys().(*syscall.Stat_t); ok {
			current, statErr := out.Stat()
			if statErr != nil {
				out.Close()
				return statErr
			}
			now, ok := current.Sys().(*syscall.Stat_t)
			if !ok {
				out.Close()
				return errors.New("runtime file ownership is unavailable")
			}
			if now.Uid != stat.Uid || now.Gid != stat.Gid {
				err = out.Chown(int(stat.Uid), int(stat.Gid))
			}
			if err == nil {
				err = out.Chmod(old.Mode().Perm() & 0666)
			}
		} else {
			err = errors.New("cannot preserve runtime-file ownership on this platform")
		}
	}
	err = errors.Join(err, out.Sync(), out.Close())
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := dest.Rename(tmp, to); err != nil {
		return err
	}
	dir, err := dest.Open(path.Dir(to))
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

func (a *App) stopMinecraft(ctx context.Context, i model.Instance) error {
	status, _ := a.runtimeStatus(ctx, i)
	if status.Ready {
		graceful, cancel := context.WithTimeout(ctx, 5*time.Second)
		a.runtimeCommand(graceful, i, "stop")
		cancel()
	}
	return a.Runtime.Stop(ctx, i)
}
