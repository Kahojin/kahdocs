// Package decisions holds decision identity and layout: ids, file names, folders.
package decisions

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/kahojin/kahdocs/internal/config"
)

// FileStampLayout prefixes decision file names.
const FileStampLayout = "20060102-1504"

// MonthLayout names the month folders.
const MonthLayout = "2006-01"

// NewID draws a random id not in taken.
func NewID(cfg *config.Config, taken map[string]bool) (string, error) {
	alphabet := []rune(cfg.Decision.IDAlphabet)
	max := big.NewInt(int64(len(alphabet)))
	for attempt := 0; attempt < 100; attempt++ {
		var b strings.Builder
		b.WriteString(cfg.Decision.IDPrefix)
		for i := 0; i < cfg.Decision.IDLength; i++ {
			n, err := rand.Int(rand.Reader, max)
			if err != nil {
				return "", err
			}
			b.WriteRune(alphabet[n.Int64()])
		}
		if id := b.String(); !taken[id] {
			return id, nil
		}
	}
	return "", fmt.Errorf("could not draw a free decision id: widen decision.id_length")
}

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

// fold maps accented Latin letters to ASCII (no dependency on a Unicode normaliser).
var fold = map[rune]string{}

func init() {
	groups := map[string]string{
		"a": "àáâãäåāăą", "c": "çćĉċč", "d": "ďđ", "e": "èéêëēĕėęě", "g": "ĝğġģ", "h": "ĥħ",
		"i": "ìíîïĩīĭįı", "j": "ĵ", "k": "ķ", "l": "ĺļľŀł", "n": "ñńņňŉ", "o": "òóôõöøōŏő",
		"r": "ŕŗř", "s": "śŝşš", "ss": "ß", "t": "ţťŧ", "u": "ùúûüũūŭůűų", "w": "ŵ", "y": "ýÿŷ", "z": "źżž",
		"ae": "æ", "oe": "œ",
	}
	for ascii, letters := range groups {
		for _, r := range letters {
			fold[r] = ascii
		}
	}
}

// Slugify turns a title into an ASCII slug of at most 60 characters.
func Slugify(title string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(title) {
		if s, ok := fold[r]; ok {
			b.WriteString(s)
		} else if r < 128 {
			b.WriteRune(r)
		} else {
			b.WriteByte(' ')
		}
	}
	slug := strings.Trim(nonSlug.ReplaceAllString(b.String(), "-"), "-")
	if len(slug) > 60 {
		slug = strings.TrimRight(slug[:60], "-")
	}
	if slug == "" {
		return "decision"
	}
	return slug
}

// FileName returns <YYYYMMDD-HHMM>_<id>_<slug>.md.
func FileName(cfg *config.Config, created time.Time, id, title string) string {
	return created.In(cfg.Loc).Format(FileStampLayout) + "_" + id + "_" + Slugify(title) + ".md"
}

// FilePrefix returns the part of the file name fixed by identity: <YYYYMMDD-HHMM>_<id>_.
func FilePrefix(cfg *config.Config, created time.Time, id string) string {
	return created.In(cfg.Loc).Format(FileStampLayout) + "_" + id + "_"
}

// Dir returns the absolute folder of a decision: <decisions>/<status>/<YYYY-MM>.
func Dir(cfg *config.Config, status string, created time.Time) string {
	return filepath.Join(cfg.DecisionDir(), status, created.In(cfg.Loc).Format(MonthLayout))
}
