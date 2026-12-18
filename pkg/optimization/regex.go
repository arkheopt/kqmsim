package optimization

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
)

var (
	regexpLineMainstat = regexp.MustCompile(`(?m)^[ \t]*([a-z0-9_]+)\s+add\s+stats\s+hp=(4780|3571)\b[^;]*;`)
	regexpLineSubstat  = regexp.MustCompile(`(?m)^[ \t]*[a-z0-9_]+\s+add\s+stats\b[^;]*;[ \t]*(?:#.*)?(?:\n|$)`)
	regexpLineCharname = regexp.MustCompile(`(?m)^[ \t]*([a-z0-9_]+)\s+char\b[^;]*;`)
	regexpLineOptions  = regexp.MustCompile(`([a-z_]+)=([0-9.]+)`)
)

var errInvalidStats = errors.New("unidentifiable main stats")

func replaceSimOutputForChar(char, src, out string) string {
	re := regexp.MustCompile(fmt.Sprintf(`(?m)^([ \t]*%v\s+add\s+stats\b.*)$`, char))
	return re.ReplaceAllString(src, fmt.Sprintf("$1\n%v;", out))
}

func removeSubstatLines(cfg string) (string, error) {
	mains := make(map[string]int)
	for _, match := range regexpLineMainstat.FindAllStringSubmatch(cfg, -1) {
		mains[match[1]]++
	}
	for _, match := range regexpLineCharname.FindAllStringSubmatch(cfg, -1) {
		if mains[match[1]] != 1 {
			return "", fmt.Errorf("%s: %w", match[1], errInvalidStats)
		}
	}

	clean := regexpLineSubstat.ReplaceAllStringFunc(cfg, func(match string) string {
		if regexpLineMainstat.MatchString(match) {
			return match
		}
		return ""
	})

	if clean != cfg {
		return clean, errors.New("warning: Config found to have existing substat information. Ignoring")
	}

	return clean, nil
}

func parseOptimizerCfg(additionalOptions string, optionsMap map[string]float64) (map[string]float64, error) {
	parsedOptions := regexpLineOptions.FindAllStringSubmatch(additionalOptions, -1)
	for _, val := range parsedOptions {
		if _, ok := optionsMap[val[1]]; ok {
			optionsMap[val[1]], _ = strconv.ParseFloat(val[2], 64)
		} else {
			err := fmt.Errorf("invalid substat optimization option found: %v: %v", val[1], val[2])
			return optionsMap, err
		}
	}

	return optionsMap, nil
}
