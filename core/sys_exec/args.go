package sys_exec

import (
	"errors"
	"strings"
	"unicode"
)

// SplitCommand parses quotes without invoking a shell. Shell operators stay literal.
func SplitCommand(input string) ([]string, error) {
	var args []string
	var current strings.Builder
	var quote rune
	started := false
	chars := []rune(input)
	for i := 0; i < len(chars); i++ {
		c := chars[i]
		if c == 0 {
			return nil, errors.New("NUL in command")
		}
		if quote == '\'' {
			if c == quote {
				quote = 0
			} else {
				current.WriteRune(c)
			}
			continue
		}
		if c == '\\' && i+1 < len(chars) && (chars[i+1] == '"' || chars[i+1] == '\\' || (quote == 0 && unicode.IsSpace(chars[i+1]))) {
			i++
			current.WriteRune(chars[i])
			started = true
			continue
		}
		if quote == '"' {
			if c == quote {
				quote = 0
			} else {
				current.WriteRune(c)
			}
			continue
		}
		if c == '\'' || c == '"' {
			quote = c
			started = true
			continue
		}
		if unicode.IsSpace(c) {
			if started {
				args = append(args, current.String())
				current.Reset()
				started = false
			}
			continue
		}
		current.WriteRune(c)
		started = true
	}
	if quote != 0 {
		return nil, errors.New("unclosed quote in command")
	}
	if started {
		args = append(args, current.String())
	}
	if len(args) == 0 || args[0] == "" {
		return nil, errors.New("command string is empty")
	}
	return args, nil
}

func ValidateArguments(args []string) error {
	if len(args) > 256 {
		return errors.New("too many arguments (maximum 256)")
	}
	total := 0
	for _, arg := range args {
		if strings.ContainsRune(arg, 0) {
			return errors.New("NUL in arguments")
		}
		total += len(arg)
	}
	if total > 65536 {
		return errors.New("arguments exceed 64 KiB")
	}
	return nil
}
