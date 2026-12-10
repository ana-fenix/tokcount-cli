package main

import (
	"bufio"
	"bytes"
	"os"
	"unicode/utf8"
)

// TokenClass groups bytes for the local token heuristic.
type TokenClass int

const (
	ClassSpace TokenClass = iota
	ClassWord
	ClassNumber
	ClassPunct
	ClassOther
)

// Stats holds counts for one file or a whole corpus.
type Stats struct {
	Tokens int `json:"tokens"`
	Bytes  int `json:"bytes"`
	Lines  int `json:"lines"`
}

// ClassOf maps a single byte to a coarse class.
func ClassOf(b byte) TokenClass {
	switch {
	case b == ' ' || b == '\t' || b == '\n' || b == '\r':
		return ClassSpace
	case b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b == '_':
		return ClassWord
	case b >= '0' && b <= '9':
		return ClassNumber
	case b < utf8.RuneSelf:
		return ClassPunct
	default:
		return ClassOther
	}
}

func splitToken(data []byte, atEOF bool) (int, []byte, error) {
	if len(data) == 0 {
		return 0, nil, nil
	}
	i := 0
	for i < len(data) && ClassOf(data[i]) == ClassSpace {
		i++
	}
	if i == len(data) {
		return len(data), nil, nil
	}
	class := ClassOf(data[i])
	j := i + 1
	for j < len(data) {
		next := ClassOf(data[j])
		if next == ClassSpace {
			break
		}
		if next != class {
			break
		}
		j++
	}
	if j == len(data) && !atEOF {
		return 0, nil, nil
	}
	return j, data[i:j], nil
}

// CountBytes counts tokens and lines in memory using bufio.Scanner.
func CountBytes(data []byte) Stats {
	stats := Stats{Bytes: len(data)}
	for _, b := range data {
		if b == '\n' {
			stats.Lines++
		}
	}
	if len(data) > 0 && data[len(data)-1] != '\n' {
		stats.Lines++
	}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Split(splitToken)
	for scanner.Scan() {
		if len(scanner.Bytes()) > 0 {
			stats.Tokens++
		}
	}
	return stats
}

// CountFile reads a regular file and returns its counts.
func CountFile(path string) (Stats, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Stats{}, err
	}
	return CountBytes(data), nil
}
