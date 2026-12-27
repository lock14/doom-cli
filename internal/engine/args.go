package engine

import (
	"fmt"
	"strings"
	"unicode"
)

// SplitCommandArgs splits raw command-line arguments respecting single quotes,
// double quotes, and backslash escapes.
func SplitCommandArgs(raw string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return []string{}, nil
	}

	var args []string
	var cur strings.Builder
	inToken := false
	inSingle := false
	inDouble := false

	runes := []rune(raw)
	for i := 0; i < len(runes); i++ {
		r := runes[i]

		if inSingle {
			if r == '\'' {
				inSingle = false
			} else {
				cur.WriteRune(r)
			}
			continue
		}

		if inDouble {
			if r == '"' {
				inDouble = false
				continue
			}
			if r == '\\' && i+1 < len(runes) && (runes[i+1] == '"' || runes[i+1] == '\\') {
				i++
				cur.WriteRune(runes[i])
				continue
			}
			cur.WriteRune(r)
			continue
		}

		if unicode.IsSpace(r) {
			if inToken {
				args = append(args, cur.String())
				cur.Reset()
				inToken = false
			}
			continue
		}

		if r == '\'' {
			inSingle = true
			inToken = true
			continue
		}
		if r == '"' {
			inDouble = true
			inToken = true
			continue
		}
		if r == '\\' && i+1 < len(runes) {
			next := runes[i+1]
			if unicode.IsSpace(next) || next == '\'' || next == '"' {
				i++
				cur.WriteRune(next)
				inToken = true
				continue
			}
		}

		cur.WriteRune(r)
		inToken = true
	}

	if inSingle {
		return nil, fmt.Errorf("unterminated single quote in arguments: %s", raw)
	}
	if inDouble {
		return nil, fmt.Errorf("unterminated double quote in arguments: %s", raw)
	}
	if inToken {
		args = append(args, cur.String())
	}
	return args, nil
}

func isSafeBareToken(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		b := s[i]
		isAlpha := (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
		isDigit := b >= '0' && b <= '9'
		switch b {
		case '_', '.', '/', ':', '=', '+', '@', '-':
			continue
		default:
			if !isAlpha && !isDigit {
				return false
			}
		}
	}
	return true
}

// ShellQuote quotes arg with POSIX single quotes when it contains spaces,
// shell metacharacters, or is empty. Safe bare tokens are returned unquoted.
func ShellQuote(arg string) string {
	if isSafeBareToken(arg) {
		return arg
	}
	return "'" + strings.ReplaceAll(arg, "'", `'\''`) + "'"
}

// JoinCommandArgs joins args using ShellQuote so values with spaces round-trip
// cleanly through SplitCommandArgs.
func JoinCommandArgs(args []string) string {
	if len(args) == 0 {
		return ""
	}
	quoted := make([]string, len(args))
	for i, a := range args {
		quoted[i] = ShellQuote(a)
	}
	return strings.Join(quoted, " ")
}

// FormatCommand renders bin and args as a copy-pasteable shell command line.
func FormatCommand(bin string, args []string) string {
	if len(args) == 0 {
		return ShellQuote(bin)
	}
	return ShellQuote(bin) + " " + JoinCommandArgs(args)
}
