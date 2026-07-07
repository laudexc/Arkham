package game

import "fmt"

type Phase string

const (
	PhaseUpkeep               Phase = "upkeep"
	PhaseMovement             Phase = "movement"
	PhaseArkhamEncounters     Phase = "arkham_encounters"
	PhaseOtherWorldEncounters Phase = "other_world_encounters"
	PhaseMythos               Phase = "mythos"
)

func (p Phase) Next() (Phase, bool, error) {
	switch p {
	case PhaseUpkeep:
		return PhaseMovement, false, nil
	case PhaseMovement:
		return PhaseArkhamEncounters, false, nil
	case PhaseArkhamEncounters:
		return PhaseOtherWorldEncounters, false, nil
	case PhaseOtherWorldEncounters:
		return PhaseMythos, false, nil
	case PhaseMythos:
		return PhaseUpkeep, true, nil
	default:
		return "", false, fmt.Errorf("неподдерживаемая фаза %q", p)
	}
}
