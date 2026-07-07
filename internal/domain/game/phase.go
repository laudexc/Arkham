package game

type Phase string

const (
	PhaseUpkeep               Phase = "upkeep"
	PhaseMovement             Phase = "movement"
	PhaseArkhamEncounters     Phase = "arkham_encounters"
	PhaseOtherWorldEncounters Phase = "other_world_encounters"
	PhaseMythos               Phase = "mythos"
)
