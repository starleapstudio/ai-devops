package gitrepo

import (
	"errors"
	"fmt"
	"io"
	"path"
	"strings"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/filemode"
)

const MaxBlobBytes = 2 * 1024 * 1024 // 2 MiB preview

var (
	ErrEmptyRepo = errors.New("empty repository")
	ErrNotFound  = errors.New("not found")
	ErrTooLarge  = errors.New("blob too large")
)

type TreeEntry struct {
	Name              string     `json:"name"`
	Path              string     `json:"path"`
	Type              string     `json:"type"` // tree | blob
	Mode              string     `json:"mode"`
	Size              int64      `json:"size,omitempty"`
	LastCommitSHA     string     `json:"lastCommitSha,omitempty"`
	LastCommitMessage string     `json:"lastCommitMessage,omitempty"`
	LastCommitTime    *time.Time `json:"lastCommitTime,omitempty"`
}

type BlobResult struct {
	Path        string `json:"path"`
	Size        int64  `json:"size"`
	IsBinary    bool   `json:"isBinary"`
	Content     string `json:"content,omitempty"`
	Truncated   bool   `json:"truncated,omitempty"`
	TooLarge    bool   `json:"tooLarge,omitempty"`
	ContentType string `json:"contentType,omitempty"`
}

type CommitInfo struct {
	SHA     string    `json:"sha"`
	Message string    `json:"message"`
	Author  string    `json:"author"`
	Email   string    `json:"email"`
	Time    time.Time `json:"time"`
}

type BranchInfo struct {
	Name   string `json:"name"`
	SHA    string `json:"sha"`
	IsHEAD bool   `json:"isHead"`
}

func openRepo(absPath string) (*git.Repository, error) {
	return git.PlainOpen(absPath)
}

func resolveRef(repo *git.Repository, refName string) (plumbing.Hash, error) {
	if refName == "" {
		refName = "main"
	}
	if len(refName) >= 7 && len(refName) <= 40 {
		h := plumbing.NewHash(refName)
		if !h.IsZero() {
			if _, err := repo.CommitObject(h); err == nil {
				return h, nil
			}
		}
	}
	candidates := []string{
		refName,
		"refs/heads/" + refName,
		"refs/tags/" + refName,
	}
	for _, c := range candidates {
		ref, err := repo.Reference(plumbing.ReferenceName(c), true)
		if err == nil {
			return ref.Hash(), nil
		}
	}
	if refName == "HEAD" {
		ref, err := repo.Head()
		if err != nil {
			return plumbing.ZeroHash, ErrEmptyRepo
		}
		return ref.Hash(), nil
	}
	return plumbing.ZeroHash, fmt.Errorf("%w: ref %s", ErrNotFound, refName)
}

func ListBranches(absPath string) ([]BranchInfo, error) {
	repo, err := openRepo(absPath)
	if err != nil {
		return nil, err
	}
	head, _ := repo.Head()
	var headName string
	if head != nil {
		headName = head.Name().Short()
	}
	iter, err := repo.Branches()
	if err != nil {
		return nil, err
	}
	defer iter.Close()

	var out []BranchInfo
	err = iter.ForEach(func(ref *plumbing.Reference) error {
		out = append(out, BranchInfo{
			Name:   ref.Name().Short(),
			SHA:    ref.Hash().String(),
			IsHEAD: ref.Name().Short() == headName,
		})
		return nil
	})
	if out == nil {
		out = []BranchInfo{}
	}
	return out, err
}

func ListCommits(absPath, refName string, limit int) ([]CommitInfo, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	repo, err := openRepo(absPath)
	if err != nil {
		return nil, err
	}
	hash, err := resolveRef(repo, refName)
	if err != nil {
		if errors.Is(err, ErrEmptyRepo) || errors.Is(err, ErrNotFound) {
			return []CommitInfo{}, nil
		}
		return nil, err
	}
	iter, err := repo.Log(&git.LogOptions{From: hash})
	if err != nil {
		return nil, err
	}
	defer iter.Close()

	var out []CommitInfo
	for i := 0; i < limit; i++ {
		c, err := iter.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		out = append(out, CommitInfo{
			SHA:     c.Hash.String(),
			Message: strings.TrimSpace(c.Message),
			Author:  c.Author.Name,
			Email:   c.Author.Email,
			Time:    c.Author.When,
		})
	}
	if out == nil {
		out = []CommitInfo{}
	}
	return out, nil
}

func ListTree(absPath, refName, dirPath string) ([]TreeEntry, error) {
	dirPath = cleanPath(dirPath)
	repo, err := openRepo(absPath)
	if err != nil {
		return nil, err
	}
	hash, err := resolveRef(repo, refName)
	if err != nil {
		if errors.Is(err, ErrEmptyRepo) || errors.Is(err, ErrNotFound) {
			return []TreeEntry{}, nil
		}
		return nil, err
	}
	commit, err := repo.CommitObject(hash)
	if err != nil {
		return nil, err
	}
	tree, err := commit.Tree()
	if err != nil {
		return nil, err
	}
	if dirPath != "" {
		tree, err = tree.Tree(dirPath)
		if err != nil {
			return nil, fmt.Errorf("%w: %s", ErrNotFound, dirPath)
		}
	}

	var out []TreeEntry
	for _, e := range tree.Entries {
		full := e.Name
		if dirPath != "" {
			full = path.Join(dirPath, e.Name)
		}
		typ := "blob"
		var size int64
		if e.Mode == filemode.Dir {
			typ = "tree"
		} else if e.Mode.IsFile() {
			if blob, err := repo.BlobObject(e.Hash); err == nil {
				size = blob.Size
			}
		}
		entry := TreeEntry{
			Name: e.Name,
			Path: full,
			Type: typ,
			Mode: e.Mode.String(),
			Size: size,
		}
		if sha, msg, when, err := lastCommitForPath(absPath, hash.String(), full); err == nil && sha != "" {
			entry.LastCommitSHA = sha
			entry.LastCommitMessage = msg
			if !when.IsZero() {
				t := when
				entry.LastCommitTime = &t
			}
		}
		out = append(out, entry)
	}
	if out == nil {
		out = []TreeEntry{}
	}
	return out, nil
}

func ReadBlob(absPath, refName, filePath string) (BlobResult, error) {
	filePath = cleanPath(filePath)
	if filePath == "" {
		return BlobResult{}, fmt.Errorf("%w: empty path", ErrNotFound)
	}
	repo, err := openRepo(absPath)
	if err != nil {
		return BlobResult{}, err
	}
	hash, err := resolveRef(repo, refName)
	if err != nil {
		return BlobResult{}, err
	}
	commit, err := repo.CommitObject(hash)
	if err != nil {
		return BlobResult{}, err
	}
	f, err := commit.File(filePath)
	if err != nil {
		return BlobResult{}, fmt.Errorf("%w: %s", ErrNotFound, filePath)
	}
	res := BlobResult{Path: filePath, Size: f.Size}
	if f.Size > MaxBlobBytes {
		res.TooLarge = true
		res.Truncated = true
		return res, nil
	}
	reader, err := f.Reader()
	if err != nil {
		return BlobResult{}, err
	}
	defer reader.Close()
	data, err := io.ReadAll(reader)
	if err != nil {
		return BlobResult{}, err
	}
	if isBinary(data) {
		res.IsBinary = true
		res.ContentType = "application/octet-stream"
		return res, nil
	}
	res.Content = string(data)
	res.ContentType = "text/plain"
	return res, nil
}

// GetCommit returns metadata for a single commit SHA (full or unique prefix via resolve).
func GetCommit(absPath, sha string) (CommitInfo, error) {
	sha = strings.TrimSpace(sha)
	if sha == "" {
		return CommitInfo{}, fmt.Errorf("%w: empty sha", ErrNotFound)
	}
	repo, err := openRepo(absPath)
	if err != nil {
		return CommitInfo{}, err
	}
	hash, err := resolveRef(repo, sha)
	if err != nil {
		return CommitInfo{}, err
	}
	c, err := repo.CommitObject(hash)
	if err != nil {
		return CommitInfo{}, fmt.Errorf("%w: %s", ErrNotFound, sha)
	}
	return CommitInfo{
		SHA:     c.Hash.String(),
		Message: strings.TrimSpace(c.Message),
		Author:  c.Author.Name,
		Email:   c.Author.Email,
		Time:    c.Author.When,
	}, nil
}

func cleanPath(p string) string {
	p = strings.TrimPrefix(p, "/")
	p = path.Clean("/" + p)
	p = strings.TrimPrefix(p, "/")
	if p == "." {
		return ""
	}
	return p
}

func isBinary(data []byte) bool {
	n := len(data)
	if n > 8000 {
		n = 8000
	}
	for i := 0; i < n; i++ {
		if data[i] == 0 {
			return true
		}
	}
	return false
}
