package compiler

// tokenKind classifies a lexical token of the prototype's linear notation.
type tokenKind int

const (
	tokenEOF tokenKind = iota
	tokenIllegal
	tokenIdent
	tokenInt
	tokenLParen
	tokenRParen
	tokenMinus
)

// token is a lexeme with its byte offset in the source.
type token struct {
	kind   tokenKind
	text   string
	offset int
}

// lexer splits source into tokens. It works on bytes: every valid lexeme is
// ASCII, so any other byte (including the start of a multi-byte UTF-8
// sequence) becomes tokenIllegal.
type lexer struct {
	source string
	pos    int
}

func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\r' || c == '\n' }
func isDigit(c byte) bool { return '0' <= c && c <= '9' }
func isLetter(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || c == '_'
}

// next returns the next token, skipping ASCII whitespace.
func (l *lexer) next() token {
	for l.pos < len(l.source) && isSpace(l.source[l.pos]) {
		l.pos++
	}
	start := l.pos
	if start == len(l.source) {
		return token{kind: tokenEOF, offset: start}
	}

	c := l.source[start]
	l.pos++
	switch {
	case c == '(':
		return token{kind: tokenLParen, text: "(", offset: start}
	case c == ')':
		return token{kind: tokenRParen, text: ")", offset: start}
	case c == '-':
		return token{kind: tokenMinus, text: "-", offset: start}
	case isDigit(c):
		for l.pos < len(l.source) && isDigit(l.source[l.pos]) {
			l.pos++
		}
		return token{kind: tokenInt, text: l.source[start:l.pos], offset: start}
	case isLetter(c):
		for l.pos < len(l.source) && (isLetter(l.source[l.pos]) || isDigit(l.source[l.pos])) {
			l.pos++
		}
		return token{kind: tokenIdent, text: l.source[start:l.pos], offset: start}
	default:
		return token{kind: tokenIllegal, text: l.source[start:l.pos], offset: start}
	}
}
