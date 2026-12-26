package voice

import (
	"io/fs"
	"path"
	"strconv"
	"strings"
)

const Folder = "voice"

type Set struct {
	clips map[string]bool
	latin func() string
}

func New(files fs.FS, latin func() string) *Set {
	s := &Set{clips: map[string]bool{}, latin: latin}
	fs.WalkDir(files, Folder, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && path.Ext(p) == ".ogg" {
			s.clips[p] = true
		}
		return nil
	})
	return s
}

func (s *Set) Find(id string) string {
	lang, rest, ok := strings.Cut(id, ".")
	if !ok {
		return ""
	}
	if lang == "la" && s.latin() == "church" {
		if p := File("la-church", rest); s.clips[p] {
			return p
		}
	}
	if p := File(lang, rest); s.clips[p] {
		return p
	}
	return ""
}

func (s *Set) Number(lang string, n int) string {
	name := strconv.Itoa(n)
	if p := s.Find(lang + ".numbers.n" + name); p != "" {
		return p
	}
	return s.Find(lang + ".numbers." + name)
}

func (s *Set) Count() int { return len(s.clips) }

func File(folder, name string) string { return Folder + "/" + folder + "/" + name + ".ogg" }
