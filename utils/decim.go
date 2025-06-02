package utils

import (
	"regexp"
)

func CmdDecim(str string) string {
	// re := regexp.MustCompile(`(?i)(\S+?)\s*(\((hex|bin)\))`)
	re := regexp.MustCompile(`(?i)(\w+)\s?\((hex|bin)\s*\)`)

	for {
		repl := false

		str = re.ReplaceAllStringFunc(str, func(match string) string {
			part := re.FindStringSubmatch(match)
			w := part[1]
			command := part[2]

			var result string
			var enable bool

			switch command {
			case "bin", "BIN":
				result, enable = ToDecimBin(w)
			case "hex", "HEX":
				result, enable = ToDecimHex(w)
			default:
				return match
			}

			if !enable {
				return w
			}
			repl = true
			return result
		})

		if !repl {
			break
		}
	}
	return str
}
