package api

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path"
	"strings"

	"github.com/gabrielpgava/newempire-server-control/internal/files"
	"github.com/gabrielpgava/newempire-server-control/internal/model"
)

type treeCopyOptions struct {
	allowReplace  bool
	excludedRoots []string
}

func copyTree(ctx context.Context, source, destination *os.Root, allowReplace bool) error {
	return copyTreeWithOptions(ctx, source, destination, treeCopyOptions{allowReplace: allowReplace})
}

func copyTreeWithOptions(ctx context.Context, source, destination *os.Root, options treeCopyOptions) error {
	copier := treeCopier{ctx: ctx, source: source, destination: destination, options: options}
	return copier.copy(".")
}

type treeCopier struct {
	ctx         context.Context
	source      *os.Root
	destination *os.Root
	options     treeCopyOptions
}

func (c treeCopier) copy(name string) error {
	if err := c.ctx.Err(); err != nil {
		return err
	}
	if name != "." && excludedTreePath(name, c.options.excludedRoots) {
		return nil
	}
	info, err := files.Check(c.source, name)
	if err != nil {
		return err
	}
	if info.IsDir() {
		if name != "." {
			if err := c.destination.Mkdir(name, 0700); err != nil && !errors.Is(err, fs.ErrExist) {
				return err
			}
			other, err := files.Check(c.destination, name)
			if err != nil {
				return err
			}
			if !other.IsDir() {
				return errors.New("copy directory collides with a file")
			}
		}
		entries, err := files.List(c.ctx, c.source, name)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if err := c.copy(entry.Path); err != nil {
				return err
			}
		}
		return nil
	}
	return c.copyFile(name, info)
}

func (c treeCopier) copyFile(name string, info fs.FileInfo) error {
	if _, err := c.destination.Lstat(name); err == nil && !c.options.allowReplace {
		return files.ErrExists
	} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := c.destination.MkdirAll(path.Dir(name), 0700); err != nil {
		return err
	}
	in, err := files.OpenRegular(c.source, name)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := path.Join(path.Dir(name), ".nesc-copy-"+model.NewID())
	out, err := c.destination.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer c.destination.Remove(tmp)
	n, copyErr := files.Copy(c.ctx, out, in, 32<<30, nil)
	syncErr := out.Sync()
	closeErr := out.Close()
	if err := errors.Join(copyErr, syncErr, closeErr); err != nil {
		return err
	}
	after, err := in.Stat()
	if err != nil {
		return err
	}
	if n != info.Size() || after.Size() != n || !after.ModTime().Equal(info.ModTime()) {
		return errors.New("source changed during staged copy")
	}
	if !c.options.allowReplace {
		return files.RenameNoReplace(c.destination, tmp, name)
	}
	if old, err := files.Check(c.destination, name); err == nil && !old.Mode().IsRegular() {
		return errors.New("copy file collides with a directory")
	}
	return c.destination.Rename(tmp, name)
}

func excludedTreePath(name string, roots []string) bool {
	for _, root := range roots {
		if name == root || strings.HasPrefix(name, root+"/") {
			return true
		}
	}
	return false
}
