package safecopy

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"testing"

	"golang.org/x/sys/unix"
)

// The two contenders form a single synchronized experiment. Run the
// isolation check on the test goroutine before releasing either contender.
type trialDir struct {
	fd    int
	check func() bool
}

func (d trialDir) mutate(op func(int) error) error {
	if d.fd < 0 || d.check == nil || !d.check() {
		return Untrusted
	}
	return op(d.fd)
}

func privateTrial(t *testing.T) trialDir {
	r := openFixture(t, fixture(t))
	return trialDir{r.anchor.fd, func() bool {
		var s unix.Stat_t
		return unix.Fstat(r.anchor.fd, &s) == nil && s.Uid == uint32(os.Geteuid()) && s.Mode == unix.S_IFDIR|0700
	}}
}

type snapshot struct {
	id     FileIdentity
	digest [32]byte
}

func (d trialDir) create(t *testing.T, name, value string) snapshot {
	t.Helper()
	must(t, d.mutate(func(dir int) error {
		fd, err := unix.Openat(dir, name, unix.O_WRONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC|unix.O_CREAT|unix.O_EXCL, 0600)
		if err != nil {
			return err
		}
		f := os.NewFile(uintptr(fd), "fixture")
		_, writeErr := f.WriteString(value)
		closeErr := f.Close()
		if writeErr != nil {
			return writeErr
		}
		return closeErr
	}))
	s := readFixture(t, d.fd, name)
	if s.id.Links != 1 || s.digest != sha256.Sum256([]byte(value)) {
		t.Fatal("new fixture mismatch")
	}
	return s
}

func readFixture(t *testing.T, dir int, name string) snapshot {
	t.Helper()
	fd, o, err := component(dir, name, false, false)
	must(t, err)
	f := os.NewFile(uintptr(fd), "fixture")
	defer f.Close()
	if o.directory || o.File.Size > 4096 {
		t.Fatal("unexpected fixture type or size")
	}
	data, err := io.ReadAll(io.LimitReader(f, 4097))
	must(t, err)
	var after unix.Stat_t
	must(t, unix.Fstat(fd, &after))
	if identity(&after) != o.File || int64(len(data)) != o.File.Size {
		t.Fatal("unstable fixture")
	}
	must(t, unix.Fstatat(dir, name, &after, unix.AT_SYMLINK_NOFOLLOW))
	if identity(&after) != o.File {
		t.Fatal("fixture name changed")
	}
	return snapshot{o.File, sha256.Sum256(data)}
}

func (s snapshot) matchesPublished(other snapshot) bool {
	// A rename or link may update ctime and link count.
	s.id.Changed, s.id.Links = other.id.Changed, other.id.Links
	return s.id.Inode != 0 && s == other
}

func experiment(strategy PublicationStrategy, dir int, source, target string) error {
	switch strategy {
	case RenameExclusive:
		return unix.RenameatxNp(dir, source, dir, target, unix.RENAME_EXCL)
	case Link:
		return unix.Linkat(dir, source, dir, target, 0)
	}
	return NotSupported
}

type candidate struct {
	name     string
	initial  snapshot
	result   error
	observed snapshot
}

type contest struct {
	final         string
	winner, loser candidate
}

func (c contest) valid() bool {
	w, l := c.winner, c.loser
	return w.result == nil && l.result == unix.EEXIST && w.name != l.name && w.initial.id.Inode != l.initial.id.Inode &&
		w.initial.matchesPublished(w.observed) && l.observed == l.initial
}

func raceCandidates(dir int, s PublicationStrategy, base string, a, b candidate) (candidate, candidate) {
	start := make(chan struct{})
	results := make(chan candidate, 2)
	for _, v := range []candidate{a, b} {
		go func() {
			<-start
			v.result = experiment(s, dir, v.name, base)
			results <- v
		}()
	}
	close(start)
	a, b = <-results, <-results
	if b.result == nil {
		return b, a
	}
	return a, b
}

func publicationTrials(t *testing.T, d trialDir, s PublicationStrategy) []contest {
	t.Helper()
	prefix := string(s)
	before := d.create(t, prefix+"-original", "keep")
	source := d.create(t, prefix+"-candidate", "candidate")
	if err := d.mutate(func(dir int) error { return experiment(s, dir, prefix+"-candidate", prefix+"-original") }); err != unix.EEXIST ||
		readFixture(t, d.fd, prefix+"-original") != before || readFixture(t, d.fd, prefix+"-candidate") != source {
		t.Fatal("conflicting entry changed")
	}
	results := make([]contest, 0, 100)
	for i := range 100 {
		base := fmt.Sprintf("%s-%d", prefix, i)
		makeCandidate := func(name string) candidate { return candidate{name: name, initial: d.create(t, name, name)} }
		a, b := makeCandidate(base+"-a"), makeCandidate(base+"-b")
		c := contest{final: base}
		must(t, d.mutate(func(dir int) error {
			c.winner, c.loser = raceCandidates(dir, s, base, a, b)
			return nil
		}))
		w, l := &c.winner, &c.loser
		if w.result != nil || l.result != unix.EEXIST {
			t.Fatal("uncertain or non-exclusive outcome")
		}
		w.observed = readFixture(t, d.fd, base)
		l.observed = readFixture(t, d.fd, l.name)
		if !c.valid() {
			t.Fatal("wrong published candidate or changed loser")
		}
		if s == RenameExclusive {
			var st unix.Stat_t
			if w.observed.id.Links != 1 || unix.Fstatat(d.fd, w.name, &st, unix.AT_SYMLINK_NOFOLLOW) != unix.ENOENT {
				t.Fatal("rename left an alias")
			}
		} else {
			if w.observed.id.Links != 2 || readFixture(t, d.fd, w.name) != w.observed {
				t.Fatal("unexpected link state")
			}
			if i != 0 {
				must(t, d.mutate(func(dir int) error {
					if readFixture(t, dir, w.name) != w.observed || readFixture(t, dir, base) != w.observed {
						return Changed
					}
					return unix.Unlinkat(dir, w.name, 0)
				}))
				w.observed = readFixture(t, d.fd, base)
				if w.observed.id.Links != 1 || !c.valid() {
					t.Fatal("final link state changed")
				}
			}
		}
		results = append(results, c)
	}
	return results
}

func TestPrivatePublicationPrimitives(t *testing.T) {
	for _, s := range []PublicationStrategy{RenameExclusive, Link} {
		t.Run(string(s), func(t *testing.T) {
			c := publicationTrials(t, privateTrial(t), s)[0]
			wrong := c
			wrong.winner.observed = c.loser.initial
			if wrong.valid() {
				t.Fatal("swapped identities accepted")
			}
			wrong = c
			wrong.winner.observed.digest = c.loser.initial.digest
			if wrong.valid() {
				t.Fatal("wrong digest accepted")
			}
			c.winner.result = unix.EIO
			if c.valid() {
				t.Fatal("uncertain result accepted")
			}
		})
	}
}

func TestOtherOccupiedNames(t *testing.T) {
	for _, s := range []PublicationStrategy{RenameExclusive, Link} {
		d := privateTrial(t)
		source := d.create(t, "candidate", "intact")
		must(t, d.mutate(func(dir int) error { return unix.Mkdirat(dir, "directory", 0700) }))
		must(t, d.mutate(func(dir int) error { return unix.Symlinkat("missing", dir, "symlink") }))
		for _, name := range []string{"directory", "symlink"} {
			var before, after unix.Stat_t
			must(t, unix.Fstatat(d.fd, name, &before, unix.AT_SYMLINK_NOFOLLOW))
			if err := d.mutate(func(dir int) error { return experiment(s, dir, "candidate", name) }); err != unix.EEXIST && err != unix.EISDIR && err != unix.ENOTDIR {
				t.Fatal("unexpected occupied name result")
			}
			must(t, unix.Fstatat(d.fd, name, &after, unix.AT_SYMLINK_NOFOLLOW))
			if identity(&before) != identity(&after) || readFixture(t, d.fd, "candidate") != source {
				t.Fatal("occupied entry changed")
			}
		}
	}
}

// Sidecars are independent pre-existing objects. Any identity drift, even
// replacement with identical bytes, invalidates a trial.
type sidecars map[string]snapshot

func (files sidecars) verify(t *testing.T, dir int, remounted bool) {
	for name, expected := range files {
		got := readFixture(t, dir, name)
		if remounted {
			expected.id.Device = got.id.Device
		}
		if got != expected {
			t.Fatal("auxiliary content or identity changed")
		}
	}
}

func sidecarTrials(t *testing.T, d trialDir, prefix string, strategies []PublicationStrategy, wait func()) sidecars {
	files := sidecars{}
	for _, s := range strategies {
		for _, kind := range []string{"temporary", "final", "directory", "unlink"} {
			name := "._" + prefix + string(s) + kind
			files[name] = d.create(t, name, "canary-"+name)
		}
	}
	if wait != nil {
		wait()
	}
	if !d.check() {
		t.Fatal("isolation lost while aging")
	}
	files.verify(t, d.fd, false)
	for _, s := range strategies {
		base := prefix + string(s)
		temp := d.create(t, base+"temporary", "temporary")
		old := d.create(t, base+"unlink", "unlink")
		must(t, d.mutate(func(dir int) error { return unix.Mkdirat(dir, base+"directory", 0700) }))
		files.verify(t, d.fd, false)
		must(t, d.mutate(func(dir int) error { return experiment(s, dir, base+"temporary", base+"final") }))
		if !temp.matchesPublished(readFixture(t, d.fd, base+"final")) {
			t.Fatal("sidecar trial winner changed")
		}
		files.verify(t, d.fd, false)
		must(t, d.mutate(func(dir int) error {
			if readFixture(t, dir, base+"unlink") != old {
				return Changed
			}
			return unix.Unlinkat(dir, base+"unlink", 0)
		}))
		files.verify(t, d.fd, false)
	}
	return files
}

func TestPrivateSidecars(t *testing.T) {
	d := privateTrial(t)
	files := sidecarTrials(t, d, "new-", []PublicationStrategy{RenameExclusive, Link}, nil)
	if len(files) != 8 {
		t.Fatal("missing canary")
	}
}
