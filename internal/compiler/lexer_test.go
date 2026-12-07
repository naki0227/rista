package compiler

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestLexer(t *testing.T) {
	tests := []struct {
		input string
		want  []token
	}{
		{"", []token{{tokenEOF, "", 0}}},
		{" \t\r\n", []token{{tokenEOF, "", 4}}},
		{"print(7 - 30)", []token{
			{tokenIdent, "print", 0}, {tokenLParen, "(", 5}, {tokenInt, "7", 6},
			{tokenMinus, "-", 8}, {tokenInt, "30", 10}, {tokenRParen, ")", 12}, {tokenEOF, "", 13},
		}},
		{"a_1 007", []token{{tokenIdent, "a_1", 0}, {tokenInt, "007", 4}, {tokenEOF, "", 7}}},
		{"7;", []token{{tokenInt, "7", 0}, {tokenIllegal, ";", 1}}},
		{" ", []token{{tokenIllegal, "\xc2", 0}}},
	}
	for _, tt := range tests {
		t.Run(strconv.Quote(tt.input), func(t *testing.T) {
			l := lexer{source: tt.input}
			for i, want := range tt.want {
				if got := l.next(); got != want {
					t.Fatalf("token %d = %+v, want %+v", i, got, want)
				}
			}
		})
	}
}

// referenceProgram is the regular expression the prototype used before the
// hand-written lexer. It is kept as an oracle for the accepted language.
var referenceProgram = regexp.MustCompile(`^print[ \t\r\n]*\([ \t\r\n]*(0|[1-9][0-9]*)[ \t\r\n]*-[ \t\r\n]*(0|[1-9][0-9]*)[ \t\r\n]*\)$`)

func referenceParse(source string) (Program, error) {
	source = strings.Trim(source, " \t\r\n")
	if source == "" {
		return Program{}, errEmpty
	}
	operands := referenceProgram.FindStringSubmatch(source)
	if operands == nil {
		return Program{}, errShape
	}
	left, err := strconv.ParseInt(operands[1], 10, 64)
	if err != nil {
		return Program{}, errLeftOverflow
	}
	right, err := strconv.ParseInt(operands[2], 10, 64)
	if err != nil {
		return Program{}, errRightOverflow
	}
	return Program{left: left, right: right}, nil
}

var parseSeeds = []string{
	"", " ", "print(7 - 3)", "\tprint (\r\n7-3 )\n", "print(0-0)", "print(7 - 3);",
	"print(07 - 3)", "print(-7 - 3)", "print(7 - 3 - 1)", "Print(7 - 3)", "print7(1-2)",
	"print(9223372036854775808 - 0)", "print(0 - 9223372036854775808)",
	"print(99999999999999999999 - 1);", "print(7 - 3)", "print(7 - 3)\x00",
	"print\v(7 - 3)", "print(7 - 3)\nprint(7 - 3)", "print()", "print(7 3)",
}

func checkMatchesReference(t *testing.T, source string) {
	t.Helper()
	got, gotErr := Parse(source)
	want, wantErr := referenceParse(source)
	if !errors.Is(gotErr, wantErr) || got != want {
		t.Errorf("Parse(%q) = %+v, %v; reference = %+v, %v", source, got, gotErr, want, wantErr)
	}
}

func TestParseMatchesReference(t *testing.T) {
	for _, source := range parseSeeds {
		checkMatchesReference(t, source)
	}
}

func FuzzParseMatchesReference(f *testing.F) {
	for _, source := range parseSeeds {
		f.Add(source)
	}
	f.Fuzz(checkMatchesReference)
}
