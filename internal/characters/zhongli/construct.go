package zhongli

import (
	"slices"

	"github.com/genshinsim/gcsim/pkg/core/construct"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

type stoneStele struct {
	snapshot         info.AttackEvent
	outcrop, removed bool
	src              int
	expiry           int
	c                *char
	dir              info.Point
	pos              info.Point
}

func (s *stoneStele) OnDestruct() {
	if s.removed {
		return
	}
	s.removed = true
	s.c.steles = slices.DeleteFunc(s.c.steles, func(other *stoneStele) bool { return s == other })
}

func (s *stoneStele) OnEnemyDestruct() {
	if !s.c.hasAccord || s.expiry <= s.c.Core.F {
		s.OnDestruct()
		return
	}
	s.outcrop = true
	s.c.Core.Tasks.Add(s.OnDestruct, s.expiry-s.c.Core.F)
}

func (s *stoneStele) Key() int                         { return s.src }
func (s *stoneStele) Type() construct.GeoConstructType { return construct.GeoConstructZhongliSkill }
func (s *stoneStele) Expiry() int                      { return s.expiry }
func (s *stoneStele) IsLimited() bool                  { return true }
func (s *stoneStele) Count() int                       { return 1 }
func (s *stoneStele) Direction() info.Point            { return s.dir }
func (s *stoneStele) Pos() info.Point                  { return s.pos }
