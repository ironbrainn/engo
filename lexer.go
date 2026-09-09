package main

import (
	"strings"
	"unicode"
)

var noiseWords = map[string]bool{
	"a": true, "an": true, "the": true, "please": true,
	"value": true, "called": true, "named": true, "should": true,
}

var phraseMap = map[string]TokenType{
	"create variable":    CREATE_VAR,
	"make dynamic field": CREATE_VAR,
	"check if":           IF_CONDITION,
	"in case that":       IF_CONDITION,
	"repeat until":       LOOP_START,
	"loop through":       LOOP_START,
}

type Lexer struct {
	input string
	pos   int
}

func NewLexer(input string) *Lexer {
	return &Lexer{input: input, pos: 0}
}

func (l *Lexer) NextToken() Token {
	for {
		l.skipWhitespace()
		if l.pos >= len(l.input) {
			return Token{Type: EOF, Literal: ""}
		}

		ch := l.input[l.pos]

		// Flexible Delimiters
		if ch == '.' || ch == '\n' {
			l.pos++
			return Token{Type: DELIMITER, Literal: string(ch)}
		}

		// Check Operators
		if ch == '>' || ch == '<' || ch == '=' {
			l.pos++
			return Token{Type: IDENT, Literal: string(ch)}
		}

		// Check Numbers
		if unicode.IsDigit(rune(ch)) {
			start := l.pos
			for l.pos < len(l.input) && unicode.IsDigit(rune(l.input[l.pos])) {
				l.pos++
			}
			return Token{Type: NUMBER, Literal: l.input[start:l.pos]}
		}

		// Multi-Word Phrases Look-ahead
		remaining := strings.ToLower(l.input[l.pos:])
		matchedPhrase := ""
		var matchedType TokenType

		for phrase, tType := range phraseMap {
			if strings.HasPrefix(remaining, phrase) {
				if len(phrase) > len(matchedPhrase) {
					matchedPhrase = phrase
					matchedType = tType
				}
			}
		}

		if matchedPhrase != "" {
			l.pos += len(matchedPhrase)
			return Token{Type: matchedType, Literal: matchedPhrase}
		}

		// Single Words / Identifiers & Noise Filtering
		if unicode.IsLetter(rune(ch)) {
			start := l.pos
			for l.pos < len(l.input) && unicode.IsLetter(rune(l.input[l.pos])) {
				l.pos++
			}
			word := l.input[start:l.pos]

			// Noise Filter Engine triggers here
			if noiseWords[strings.ToLower(word)] {
				continue // Skip the noise word and get the next token!
			}
			return Token{Type: IDENT, Literal: word}
		}

		// Illegal character
		l.pos++
		return Token{Type: ILLEGAL, Literal: string(ch)}
	}
}

func (l *Lexer) skipWhitespace() {
	for l.pos < len(l.input) && (l.input[l.pos] == ' ' || l.input[l.pos] == '\t' || l.input[l.pos] == '\r') {
		l.pos++
	}
}
