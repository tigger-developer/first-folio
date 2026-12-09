// ABOUTME: Specifies deterministic actor membership for W085 highlighted copies.
// ABOUTME: Covers compound cues, collectives, aliases and Unicode boundaries.
package play

import "testing"

func TestRT085_1SemanticActorSelection(t *testing.T) {
	doc := Document{Events: []Event{
		{Kind: EventCharacterTableStart},
		{Kind: EventCharacterTableRow, Name: "ALICE"},
		{Kind: EventCharacterTableRow, Name: "BOB"},
		{Kind: EventCharacterTableRow, Name: "NIGEL"},
		{Kind: EventCharacterTableRow, Name: "DORA"},
		{Kind: EventCharacterTableEnd},
		{Kind: EventCharacter, Name: "ALICE", Direction: "quietly"},
		{Kind: EventDialogue, Text: "Alice only"},
		{Kind: EventCharacter, Name: "ALICE and BOB"},
		{Kind: EventDialogue, Text: "Two by word"},
		{Kind: EventCharacter, Name: "ALICE & BOB"},
		{Kind: EventDialogue, Text: "Two by ampersand"},
		{Kind: EventCharacter, Name: "ALICE, BOB and NIGEL", Direction: "together"},
		{Kind: EventDialogue, Text: "Three together"},
		{Kind: EventCharacter, Name: "ALL"},
		{Kind: EventDialogue, Text: "All together"},
		{Kind: EventCharacter, Name: "EVERYONE"},
		{Kind: EventDialogue, Text: "Everyone together"},
		{Kind: EventCharacter, Name: "EVE"},
		{Kind: EventDialogue, Text: "Undeclared speaker"},
		{Kind: EventStageDirection, Text: "DORA crosses."},
	}}
	plans, err := BuildActorPlans(doc)
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 5 {
		t.Fatalf("plans=%v", plans)
	}
	byName := actorPlansByName(plans)
	for _, name := range []string{"ALICE", "BOB", "NIGEL", "DORA", "EVE"} {
		if byName[name] == nil {
			t.Errorf("missing plan %s", name)
		}
		for _, index := range []int{14, 15, 16, 17} {
			if !byName[name].Selected[index] {
				t.Errorf("%s missing collective event %d", name, index)
			}
		}
	}
	for _, name := range []string{"ALICE", "BOB", "NIGEL"} {
		if !byName[name].Selected[12] || !byName[name].Selected[13] {
			t.Errorf("%s missing three-person speech", name)
		}
	}
	if byName["DORA"].Selected[12] || byName["EVE"].Selected[12] {
		t.Error("three-person speech leaked to non-participant")
	}
	for _, forbidden := range []string{"ALL", "EVERYONE", "ALICE AND BOB", "ALICE, BOB AND NIGEL"} {
		if byName[forbidden] != nil {
			t.Errorf("combined plan created: %s", forbidden)
		}
	}
}

func TestRT085_2DirectionMatching(t *testing.T) {
	doc := Document{Events: []Event{
		{Kind: EventCharacterTableRow, Name: "ALICE (ALLY)"},
		{Kind: EventCharacterTableRow, Name: "BOB"},
		{Kind: EventStageDirection, Text: "Alice enters."},
		{Kind: EventStageDirection, Text: "Ally leaves."},
		{Kind: EventStageDirection, Text: "ALL turn."},
		{Kind: EventStageDirection, Text: "EVERYONE sits."},
		{Kind: EventStageDirection, Text: "A SMALL sound."},
		{Kind: EventStageDirection, Text: "A door closes."},
		{Kind: EventStageDirection, Text: "Alice looks at Bob."},
	}}
	plans, err := BuildActorPlans(doc)
	if err != nil {
		t.Fatal(err)
	}
	byName := actorPlansByName(plans)
	for _, index := range []int{2, 3, 4, 5, 8} {
		if !byName["ALICE"].Selected[index] {
			t.Errorf("Alice missing direction %d", index)
		}
	}
	for _, index := range []int{4, 5, 8} {
		if !byName["BOB"].Selected[index] {
			t.Errorf("Bob missing direction %d", index)
		}
	}
	for _, index := range []int{6, 7} {
		if byName["ALICE"].Selected[index] || byName["BOB"].Selected[index] {
			t.Errorf("unattributed direction %d selected", index)
		}
	}
}

func actorPlansByName(plans []ActorPlan) map[string]*ActorPlan {
	result := map[string]*ActorPlan{}
	for index := range plans {
		result[plans[index].Primary] = &plans[index]
	}
	return result
}
