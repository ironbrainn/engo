package main

import (
	"strings"
	"unicode"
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
	"repeat until":       LOOP_START,
	"loop through":       LOOP_START,
	"end check":          END_BLOCK,
	"stop here":          END_BLOCK,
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
		if ch == '.' || ch == '\n' {
			l.pos++
			return Token{Type: DELIMITER, Literal: string(ch)}
		}

		if ch == '"' {
			return l.readString()
		}

		if ch == '+' {
			l.pos++
			return Token{Type: PLUS, Literal: "+"}
		}
		if ch == '-' {
			l.pos++
			return Token{Type: MINUS, Literal: "-"}
		}
		if ch == '*' {
			l.pos++
			return Token{Type: MULTIPLY, Literal: "*"}
		}
		if ch == '/' {
			l.pos++
			return Token{Type: DIVIDE, Literal: "/"}
		}

		if unicode.IsDigit(rune(ch)) {
			start := l.pos
			for l.pos < len(l.input) && unicode.IsDigit(rune(l.input[l.pos])) {
				l.pos++
			}
			return Token{Type: NUMBER, Literal: l.input[start:l.pos]}
		}

		remaining := strings.ToLower(l.input[l.pos:])
		matchedPhrase := ""
		var matchedType TokenType

		for phrase, tType := range phraseMap {
			if strings.HasPrefix(remaining, phrase) {
				phraseLen := len(phrase)
				if phraseLen > len(matchedPhrase) {
					nextPos := l.pos + phraseLen
					if nextPos == len(l.input) || !(unicode.IsLetter(rune(l.input[nextPos])) || unicode.IsDigit(rune(l.input[nextPos])) || l.input[nextPos] == '_') {
						matchedPhrase = phrase
						matchedType = tType
					}
				}
			}
		}

		if matchedPhrase != "" {
			l.pos += len(matchedPhrase)
			return Token{Type: matchedType, Literal: matchedPhrase}
		}

		if unicode.IsLetter(rune(ch)) {
			start := l.pos
			for l.pos < len(l.input) && (unicode.IsLetter(rune(l.input[l.pos])) || unicode.IsDigit(rune(l.input[l.pos])) || l.input[l.pos] == '_') {
				l.pos++
			}
			word := l.input[start:l.pos]

			if noiseWords[strings.ToLower(word)] {
				continue
			}
			return Token{Type: IDENT, Literal: word}
		}

		l.pos++
		return Token{Type: ILLEGAL, Literal: string(ch)}
	}
}

func (l *Lexer) skipWhitespace() {
	for l.pos < len(l.input) && (l.input[l.pos] == ' ' || l.input[l.pos] == '\t' || l.input[l.pos] == '\r') {
		l.pos++
	}
}

func (l *Lexer) readString() Token {
	l.pos++
	var literal strings.Builder
	for l.pos < len(l.input) {
		ch := l.input[l.pos]
		if ch == '"' {
			l.pos++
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
		literal.WriteByte(ch)
		l.pos++
	}
	return Token{Type: STRING, Literal: literal.String()}
}
