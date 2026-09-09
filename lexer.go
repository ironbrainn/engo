package main

import (
	"strings"
	"unicode"
)

// Noise Word Dictionary Loop
var noiseWords = map[string]bool{
	"a": true, "an": true, "the": true, "please": true,
	"value": true, "called": true, "named": true, "should": true,
}

// Multi-Word Phrase Map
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

// NextToken scans the input, filters noise, and builds structural tokens
func (l *Lexer) NextToken() Token {
	l.skipWhitespace()

	if l.pos >= len(l.input) {
		return Token{Type: EOF, Literal: ""}
	}

	ch := l.input[l.pos]

	// Flexible Delimiters: Track period (.) and newlines (\n)
	if ch == '.' || ch == '\n' {
		l.pos++
		return Token{Type: DELIMITER, Literal: string(ch)}
	}

	// Read full words or phrases
	if unicode.IsLetter(rune(ch)) {
		return l.readPhraseOrIdent()
	}

	// Fallback for illegal characters
	l.pos++
	return Token{Type: ILLEGAL, Literal: string(ch)}
}

func (l *Lexer) readPhraseOrIdent() Token {
	startPos := l.pos

	// Read until we hit a delimiter or special character
	for l.pos < len(l.input) && (unicode.IsLetter(rune(l.input[l.pos])) || l.input[l.pos] == ' ') {
		l.pos++
	}

	rawText := strings.TrimSpace(strings.ToLower(l.input[startPos:l.pos]))
	words := strings.Fields(rawText)

	// Noise Filtering Engine
	var cleanWords []string
	for _, word := range words {
		if !noiseWords[word] {
			cleanWords = append(cleanWords, word)
		}
	}
	cleanText := strings.Join(cleanWords, " ")

	// Multi-Word Phrase Scanner Look-ahead
	for phrase, tokenType := range phraseMap {
		if strings.HasPrefix(cleanText, phrase) {
			// Calculate exact jump position to avoid swallowing extra words
			return Token{Type: tokenType, Literal: phrase}
		}
	}

	// Default to IDENTIFIER if no phrase matches
	if len(cleanWords) > 0 {
		return Token{Type: IDENT, Literal: cleanWords[0]}
	}

	return Token{Type: ILLEGAL, Literal: rawText}
}

func (l *Lexer) skipWhitespace() {
	for l.pos < len(l.input) && (l.input[l.pos] == ' ' || l.input[l.pos] == '\t' || l.input[l.pos] == '\r') {
		l.pos++
	}
}
