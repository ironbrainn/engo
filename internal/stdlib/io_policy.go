package stdlib

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"engo/internal/object"
)

const DefaultMaxFileSize int64 = 10 * 1024 * 1024

var ErrSecurityPolicy = errors.New("security policy violation")

type IOPolicy struct {
	DisableIO   bool
	AllowDir    string
	MaxFileSize int64
}

func (p IOPolicy) maxBytes() int64 {
	if p.MaxFileSize <= 0 {
		return DefaultMaxFileSize
	}
	return p.MaxFileSize
}

func (p IOPolicy) ResolvePath(rawPath string) (string, error) {
	if p.DisableIO {
		return "", fmt.Errorf("%w: file I/O is disabled", ErrSecurityPolicy)
	}
	if rawPath == "" || strings.ContainsRune(rawPath, 0) {
		return "", fmt.Errorf("invalid file path")
	}
	if p.AllowDir == "" {
		return rawPath, nil
	}

	rootAbs, err := filepath.Abs(p.AllowDir)
	if err != nil {
		return "", fmt.Errorf("%w: invalid allowed directory %q", ErrSecurityPolicy, p.AllowDir)
	}
	rootReal, err := filepath.EvalSymlinks(rootAbs)
	if err != nil {
		return "", fmt.Errorf("%w: allowed directory %q is not accessible", ErrSecurityPolicy, p.AllowDir)
	}

	targetAbs, err := filepath.Abs(rawPath)
	if err != nil {
		return "", fmt.Errorf("invalid file path %q: %s", rawPath, err)
	}
	targetReal, err := resolveWithSymlinks(targetAbs)
	if err != nil {
		return "", fmt.Errorf("could not resolve file path %q: %s", rawPath, err)
	}

	rel, err := filepath.Rel(rootReal, targetReal)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("%w: %q is outside allowed directory", ErrSecurityPolicy, rawPath)
	}
	return targetReal, nil
}

func resolveWithSymlinks(absPath string) (string, error) {
	cur := filepath.Clean(absPath)
	var missing []string

	for {
		realPath, err := filepath.EvalSymlinks(cur)
		if err == nil {
			for i := len(missing) - 1; i >= 0; i-- {
				realPath = filepath.Join(realPath, missing[i])
			}
			return filepath.Clean(realPath), nil
		}
		if !os.IsNotExist(err) {
			return "", err
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return absPath, nil
		}
		missing = append(missing, filepath.Base(cur))
		cur = parent
	}
}

func (p IOPolicy) ReadFile(rawPath string) (string, error) {
	resolved, err := p.ResolvePath(rawPath)
	if err != nil {
		return "", err
	}
	f, err := os.Open(resolved)
	if err != nil {
		return "", fmt.Errorf("could not read file %q: %s", rawPath, err)
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return "", fmt.Errorf("could not read file %q: %s", rawPath, err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("could not read file %q: path is a directory", rawPath)
	}

	limit := p.maxBytes()
	if info.Size() > limit {
		return "", fmt.Errorf("file %q exceeds maximum allowed size (%d bytes)", rawPath, limit)
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return "", fmt.Errorf("could not read file %q: %s", rawPath, err)
	}
	if int64(len(data)) > limit {
		return "", fmt.Errorf("file %q exceeds maximum allowed size (%d bytes)", rawPath, limit)
	}
	return string(data), nil
}

func (p IOPolicy) WriteFile(rawPath, content string) error {
	resolved, err := p.ResolvePath(rawPath)
	if err != nil {
		return err
	}
	if limit := p.maxBytes(); int64(len(content)) > limit {
		return fmt.Errorf("write to %q exceeds maximum allowed size (%d bytes)", rawPath, limit)
	}
	if err := os.WriteFile(resolved, []byte(content), 0o644); err != nil {
		return fmt.Errorf("could not write file %q: %s", rawPath, err)
	}
	return nil
}

func (p IOPolicy) AppendFile(rawPath, content string) error {
	resolved, err := p.ResolvePath(rawPath)
	if err != nil {
		return err
	}
	limit := p.maxBytes()
	if int64(len(content)) > limit {
		return fmt.Errorf("append to %q exceeds maximum allowed size (%d bytes)", rawPath, limit)
	}
	if info, err := os.Stat(resolved); err == nil && info.Size()+int64(len(content)) > limit {
		return fmt.Errorf("append to %q exceeds maximum allowed size (%d bytes)", rawPath, limit)
	}
	f, err := os.OpenFile(resolved, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("could not append to file %q: %s", rawPath, err)
	}
	defer f.Close()
	if _, err := f.WriteString(content); err != nil {
		return fmt.Errorf("could not append to file %q: %s", rawPath, err)
	}
	return nil
}

func (p IOPolicy) FileExists(rawPath string) (bool, error) {
	resolved, err := p.ResolvePath(rawPath)
	if err != nil {
		return false, err
	}
	_, err = os.Stat(resolved)
	return err == nil, nil
}

func IsFileIOBuiltin(name string) bool {
	return name == "read_file" || name == "write_file" || name == "append_file" || name == "file_exists"
}

func CallFileIO(name string, policy IOPolicy, args ...object.Object) (object.Object, error) {
	path, err := expectString(name, args[0])
	if err != nil {
		return nil, err
	}
	switch name {
	case "read_file":
		data, err := policy.ReadFile(path)
		if err != nil {
			return nil, err
		}
		return &object.String{Value: data}, nil
	case "file_exists":
		exists, err := policy.FileExists(path)
		if err != nil {
			return nil, err
		}
		return object.FromBool(exists), nil
	case "write_file", "append_file":
		content, err := expectString(name, args[1])
		if err != nil {
			return nil, err
		}
		if name == "write_file" {
			err = policy.WriteFile(path, content)
		} else {
			err = policy.AppendFile(path, content)
		}
		if err != nil {
			return nil, err
		}
		return object.Nothing, nil
	}
	return nil, fmt.Errorf("unknown file I/O builtin: %s", name)
}
