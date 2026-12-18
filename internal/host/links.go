package host

import (
	"crypto/rand"
	"sync"
)

// linkAlphabet has no look-alike characters (no 0, o, 1, l, i), so a link read aloud or typed is
// less likely to be mistyped. 31 characters, 8 of them give about 39 bits.
const linkAlphabet = "abcdefghjkmnpqrstuvwxyz23456789"

const linkLength = 8

// linkStore holds the one current id of the speaker link /s/<id>. New link replaces it, and the
// old id stops working at once.
type linkStore struct {
	mu sync.Mutex
	id string
}

func newLinkStore() (*linkStore, error) {
	id, err := randomLinkID()
	if err != nil {
		return nil, err
	}
	return &linkStore{id: id}, nil
}

func randomLinkID() (string, error) {
	b := make([]byte, linkLength)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	out := make([]byte, linkLength)
	for i, v := range b {
		// 256 is not a multiple of 31; the bias is below 4 percent per character and the id is not a
		// secret that protects data, only a way to tell old links from the new one.
		out[i] = linkAlphabet[int(v)%len(linkAlphabet)]
	}
	return string(out), nil
}

// Current returns the id of the valid link.
func (l *linkStore) Current() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.id
}

// Valid reports whether id is the current link id. A nil store accepts every valid-looking id, which
// the tests of the speaker side use.
func (l *linkStore) Valid(id string) bool {
	if l == nil {
		return speakerIDPattern.MatchString(id)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return id != "" && id == l.id
}

// Rotate makes a new id different from the old one and returns it.
func (l *linkStore) Rotate() (string, error) {
	for {
		id, err := randomLinkID()
		if err != nil {
			return "", err
		}
		l.mu.Lock()
		if id != l.id {
			l.id = id
			l.mu.Unlock()
			return id, nil
		}
		l.mu.Unlock()
	}
}
