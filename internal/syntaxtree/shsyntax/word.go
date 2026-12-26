package shsyntax

import (
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

func wordToString(w *syntax.Word) string {
	if w == nil {
		return ""
	}
	var b strings.Builder
	allLiteral := true
	for _, part := range w.Parts {
		switch p := part.(type) {
		case *syntax.Lit:
			b.WriteString(unescapeShellLit(p.Value, false))
		case *syntax.SglQuoted:
			b.WriteString(p.Value)
		case *syntax.DblQuoted:
			for _, dp := range p.Parts {
				if lit, ok := dp.(*syntax.Lit); ok {
					b.WriteString(unescapeShellLit(lit.Value, true))
				} else {
					allLiteral = false
					break
				}
			}
		default:
			allLiteral = false
		}
		if !allLiteral {
			break
		}
	}
	if allLiteral {
		return b.String()
	}
	b.Reset()
	printer := syntax.NewPrinter()
	_ = printer.Print(&b, w)
	s := strings.TrimSpace(b.String())
	s = strings.TrimPrefix(strings.TrimPrefix(s, `"`), `'`)
	s = strings.TrimSuffix(strings.TrimSuffix(s, `"`), `'`)
	return s
}

func unescapeShellLit(s string, inDoubleQuote bool) string {
	if !strings.ContainsRune(s, '\\') {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			next := s[i+1]
			if !inDoubleQuote || next == '"' || next == '\\' || next == '$' || next == '`' || next == '\n' {
				if next != '\n' {
					b.WriteByte(next)
				}
				i++
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
