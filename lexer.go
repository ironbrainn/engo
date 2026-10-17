package main

import (
	"sort"
	"strings"
)

var noiseWords = map[string]bool{
	"a": true, "an": true, "the": true, "please": true,
	"value": true, "called": true, "named": true, "should": true,
	"it": true, "by": true, "with": true,
}

var phraseMap = map[string]TokenType{
	"create variable":    CREATE_VAR,
	"make dynamic field": CREATE_VAR,
	"check if":           IF_CONDITION,
	"in case that":       IF_CONDITION,
	"repeat while":       LOOP_START,
	"repeat until":       LOOP_UNTIL,
	"end check":          END_CHECK,
	"end repeat":         END_REPEAT,
	"stop here":          END_BLOCK,
	"show":               SHOW,
	"set to":             ASSIGN,
	"is now":             ASSIGN,
	"plus":               PLUS,
	"added with":         PLUS,
	"minus":              MINUS,
	"subtracted by":      MINUS,
	"times":              MULTIPLY,
	"multiplied by":      MULTIPLY,
	"divided by":         DIVIDE,
	"is equal to":        EQUAL,
	"equals":             EQUAL,
	"is greater than":    GREATER_THAN,
	"is less than":       LESS_THAN,
}

// sortedPhrases holds the phrases longest-first so the longest match always
// wins, deterministically (map iteration order is random in Go).
var sortedPhrases = func() []string {
	phrases := make([]string, 0, len(phraseMap))
	for p := range phraseMap {
		phrases = append(phrases, p)
	}
	sort.Slice(phrases, func(i, j int) bool {
		if len(phrases[i]) != len(phrases[j]) {
			return len(phrases[i]) > len(phrases[j])
		}
		return phrases[i] < phrases[j]
	})
	return phrases
}()

type Lexer struct {
	input     string
	pos       int
	line      int // current 1-based line
	lineStart int // byte offset where the current line begins
}

func NewLexer(input string) *Lexer {
	return &Lexer{input: input, pos: 0, line: 1, lineStart: 0}
}

func isLetterByte(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')
}

func isDigitByte(ch byte) bool { return ch >= '0' && ch <= '9' }

func isWordByte(ch byte) bool { return isLetterByte(ch) || isDigitByte(ch) || ch == '_' }

func (l *Lexer) token(t TokenType, literal string, start int) Token {
	return Token{Type: t, Literal: literal, Line: l.line, Col: start - l.lineStart + 1}
}

func (l *Lexer) NextToken() Token {
	for {
		l.skipWhitespace()
		if l.pos >= len(l.input) {
			return l.token(EOF, "", l.pos)
		}

		start := l.pos
		ch := l.input[l.pos]

		switch ch {
		case '\n':
			tok := l.token(DELIMITER, "\n", start)
			l.pos++
			l.line++
			l.lineStart = l.pos
			return tok
		case '.':
			l.pos++
			return l.token(DELIMITER, ".", start)
		case '"':
			return l.readString()
		case '+':
			l.pos++
			return l.token(PLUS, "+", start)
		case '-':
			l.pos++
			return l.token(MINUS, "-", start)
		case '*':
			l.pos++
			return l.token(MULTIPLY, "*", start)
		case '/':
			l.pos++
			return l.token(DIVIDE, "/", start)
		}

		if isDigitByte(ch) {
			for l.pos < len(l.input) && isDigitByte(l.input[l.pos]) {
				l.pos++
			}
			return l.token(NUMBER, l.input[start:l.pos], start)
		}

		if phrase, tType, ok := l.matchPhrase(); ok {
			l.pos += len(phrase)
			return l.token(tType, phrase, start)
		}

		if isLetterByte(ch) {
			for l.pos < len(l.input) && isWordByte(l.input[l.pos]) {
				l.pos++
			}
			word := l.input[start:l.pos]
			if noiseWords[strings.ToLower(word)] {
				continue
			}
			return l.token(IDENT, word, start)
		}

		l.pos++
		return l.token(ILLEGAL, string(ch), start)
	}
}

// matchPhrase reports the longest keyword phrase starting at the current
// position (case-insensitive, whole-word). It never copies the input.
func (l *Lexer) matchPhrase() (string, TokenType, bool) {
	rest := l.input[l.pos:]
	for _, phrase := range sortedPhrases {
		n := len(phrase)
		if len(rest) < n || !strings.EqualFold(rest[:n], phrase) {
			continue
		}
		if n < len(rest) && isWordByte(rest[n]) {
			continue
		}
		return phrase, phraseMap[phrase], true
	}
	return "", "", false
}

func (l *Lexer) skipWhitespace() {
	for l.pos < len(l.input) && (l.input[l.pos] == ' ' || l.input[l.pos] == '\t' || l.input[l.pos] == '\r') {
		l.pos++
	}
}

func (l *Lexer) readString() Token {
	startLine, startCol := l.line, l.pos-l.lineStart+1
	l.pos++ // opening quote
	var literal strings.Builder
	closed := false
	for l.pos < len(l.input) {
		ch := l.input[l.pos]
		if ch == '"' {
			l.pos++
			closed = true
			break
		}
		if ch == '\\' && l.pos+1 < len(l.input) {
			next := l.input[l.pos+1]
			switch next {
			case 'n':
				literal.WriteByte('\n')
			case 't':
				literal.WriteByte('\t')
			case 'r':
				literal.WriteByte('\r')
			case '"':
				literal.WriteByte('"')
			case '\\':
				literal.WriteByte('\\')
			default:
				literal.WriteByte(next)
			}
			l.pos += 2
			continue
		}
		if ch == '\n' {
			l.line++
			l.lineStart = l.pos + 1
		}
		literal.WriteByte(ch)
		l.pos++
	}
	if !closed {
		return Token{Type: ILLEGAL, Literal: "unterminated string", Line: startLine, Col: startCol}
	}
	return Token{Type: STRING, Literal: literal.String(), Line: startLine, Col: startCol}
}
