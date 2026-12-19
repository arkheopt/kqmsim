package optimization

import (
	"errors"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/model"
	"github.com/genshinsim/gcsim/pkg/shortcut"
	"github.com/genshinsim/gcsim/pkg/simulator"
)

var critMain = regexp.MustCompile(`\s(cr|cd)\s*=\s*([0-9.]+)([\s;])`)

func balanceCirclet(clean string, cfg *info.ActionList, index, fixed int) (string, error) {
	if index < 0 || index >= len(cfg.Characters) {
		return "", errors.New("invalid character for auto circlet")
	}
	for _, main := range regexpLineMainstat.FindAllStringSubmatch(clean, -1) {
		if shortcut.CharNameToKey[main[1]] != cfg.Characters[index].Base.Key {
			continue
		}
		match := critMain.FindStringSubmatch(main[0])
		if match == nil || len(critMain.FindAllString(main[0], -1)) != 1 {
			return clean, nil
		}
		value, err := strconv.ParseFloat(match[2], 64)
		if err != nil {
			return clean, nil
		}
		if match[1] == "cd" {
			value /= 2
		}
		var rate float64
		switch {
		case math.Abs(value-.311) < .001:
			rate = .311
		case math.Abs(value-.232) < .001:
			rate = .232
		default:
			return clean, nil
		}
		team, err := simulator.GenerateCharacterDetails(cfg)
		if err != nil {
			return "", err
		}
		cr, cd := projectedCrit(team, index, fixed)
		stat := "cr"
		if math.Min(1, cr+rate)*cd < math.Min(1, cr)*(cd+2*rate)-1e-12 {
			stat = "cd"
			rate *= 2
		}
		if stat == match[1] {
			return clean, nil
		}
		replacement := match[0][:1] + stat + "=" + strconv.FormatFloat(rate, 'f', 3, 64) + match[3]
		line := strings.Replace(main[0], match[0], replacement, 1)
		return regexpLineMainstat.ReplaceAllStringFunc(clean, func(original string) string {
			if original == main[0] {
				return line
			}
			return original
		}), nil
	}
	return clean, nil
}

func projectedCrit(team []*model.Character, index, fixed int) (float64, float64) {
	c := team[index]
	cr := c.SnapshotStats[attributes.CR] - c.Stats[attributes.CR] + float64(fixed)*.0331
	cd := c.SnapshotStats[attributes.CD] - c.Stats[attributes.CD] + float64(fixed)*.0662
	// Conditional bonuses are estimates for selection only. The simulator applies their actual uptime.
	for key, count := range c.Sets {
		if count < 4 {
			continue
		}
		switch key {
		case "marechausseehunter":
			cr += .36
		case "obsidiancodex":
			cr += .40
		case "adaycarvedfromrisingwinds":
			cr += .20
		case "nightoftheskysunveiling":
			cr += .30
		case "scarletproof":
			cr += .16
		}
	}
	if c.Name == "clorinde" && c.MaxLevel >= 70 {
		cr += .20
	}
	if c.Weapon.GetName() == "calamityofeshu" {
		cr += .06 + .02*float64(c.Weapon.Refine)
	}
	if c.Name == "mizuki" && c.Cons >= 6 {
		scale := min(500., max(0., c.SnapshotStats[attributes.EM]+19.82*float64(fixed)-500))
		cr += scale * .0004
		cd += scale * .0016
	}
	cryo := 0
	for _, member := range team {
		if member.Element == "cryo" {
			cryo++
		}
		switch member.Name {
		case "mona":
			if member.Cons >= 4 {
				cr += .15
			}
		case "illuga":
			if c.Element == "geo" {
				cr += .05
				if member.Cons >= 6 {
					cr += .05
				}
			}
		case "faruzan":
			if member.Cons >= 6 && c.Element == "anemo" {
				cd += .4
			}
		case "escoffier", "xilonen":
			if c.Element == "cryo" && (member.Name == "escoffier" && member.Cons >= 1 || member.Name == "xilonen" && member.Cons >= 2) {
				cd += .6
			}
		case "columbina":
			if member.Cons >= 6 {
				switch c.Element {
				case "hydro", "geo", "electro", "dendro":
					cd += .8
				}
			}
		}
	}
	if cryo >= 2 && len(team) == 4 {
		cr += .15
	}
	return cr, cd
}
