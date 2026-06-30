package table

import (
	"strings"
	"unicode/utf8"

	runewidth "github.com/mattn/go-runewidth"
)

type ansiBlob []ansiSegment

func (a ansiBlob) Strip() string {
	var output string
	for _, segment := range a {
		output += segment.value
	}
	return output
}

func (a ansiBlob) TrimSpace() ansiBlob {
	return newANSI(strings.TrimSpace(a.String()))
}

func (a ansiBlob) Len() int {
	var c int
	for _, segment := range a {
		c += runewidth.StringWidth(segment.value)
	}
	return c
}

func (a ansiBlob) String() string {
	var output string
	for _, segment := range a {
		output += segment.style + segment.value
	}
	return output
}

func (a ansiBlob) ANSI() string {
	var output string
	for _, segment := range a {
		output += segment.style
	}
	return simplifyANSI(output)
}

func simplifyANSI(input string) string {
	parts := strings.Split(input, "\x1b[0m")
	return parts[len(parts)-1]
}

// Cut splits the blob at the given display width, measured the same way as
// Len (using runewidth). The first returned blob has a display width no greater
// than width; the remainder is returned as the second blob.
func (a ansiBlob) Cut(width int) (ansiBlob, ansiBlob) {
	var current int
	var outputBefore string
	var outputAfter string
	var found bool
	for _, segment := range a {
		if found {
			outputAfter += segment.style + segment.value
			continue
		}
		segWidth := runewidth.StringWidth(segment.value)
		if width < current+segWidth {
			runes := []rune(segment.value)
			localWidth := width - current
			split := 0
			used := 0
			for i, r := range runes {
				rw := runewidth.RuneWidth(r)
				if used+rw > localWidth {
					break
				}
				used += rw
				split = i + 1
			}
			if split == 0 && len(runes) > 0 {
				split = 1 // always make progress, even if a wide rune overflows
			}
			outputBefore += string(runes[:split])
			outputAfter = segment.style + string(runes[split:])
			found = true
			continue
		}
		outputBefore += segment.style + segment.value
		current += segWidth
	}
	return newANSI(outputBefore), newANSI(outputAfter)
}

func (a ansiBlob) Words() []ansiBlob {
	var output []ansiBlob
	words := strings.Split(a.String(), " ")
	var ansi string
	for _, word := range words {
		w := newANSI(word).TrimSpace()
		ansi = simplifyANSI(ansi + w.ANSI())
		if w.Len() == 0 {
			continue
		}
		output = append(output, w)
	}
	return output
}

type ansiSegment struct {
	value string
	style string
}

func newANSI(input string) ansiBlob {
	var output []ansiSegment
	var current ansiSegment
	inCSI := false
	prev := rune(0)
	for _, r := range input {
		if inCSI {
			current.style += string(r)
			if r >= 0x40 && r <= 0x7E {
				inCSI = false
			}
		} else if r == '[' && prev == 0x1b {
			current.value = current.value[:utf8.RuneCountInString(current.value)-1]
			if current.value != "" {
				output = append(output, current)
				current = ansiSegment{}
			}
			inCSI = true
			current.style += "\x1b["
		} else {
			current.value = current.value + string(r)
		}
		prev = r
	}
	if current.value != "" || current.style != "" {
		output = append(output, current)
	}
	return output
}
