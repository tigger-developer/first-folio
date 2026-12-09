// ABOUTME: Declares semantic actor-copy planning at the parsed play boundary.
// ABOUTME: The W085 implementation follows its test-code checkpoint.
package play

import (
	"regexp"
	"sort"
	"strings"
)

type ActorPlan struct {
	Primary  string
	Aliases  []string
	Selected map[int]bool
}

func BuildActorPlans(doc Document) ([]ActorPlan, error) {
	return buildActorPlans(doc, doc)
}

// BuildActorPlansWithCast retains identities from the unfiltered document while
// selecting event indexes only from the visible document.
func BuildActorPlansWithCast(doc, castSource Document) ([]ActorPlan, error) {
	return buildActorPlans(doc, castSource)
}

func buildActorPlans(doc, castSource Document) ([]ActorPlan, error) {
	actors := map[string]*ActorPlan{}
	lookup := map[string]string{}
	add := func(primary string, aliases []string) {
		primary = strings.TrimSpace(primary)
		if primary == "" || collectiveActor(primary) {
			return
		}
		key := strings.ToUpper(primary)
		plan := actors[key]
		if plan == nil {
			plan = &ActorPlan{Primary: primary, Selected: map[int]bool{}}
			actors[key] = plan
		}
		for _, alias := range aliases {
			alias = strings.TrimSpace(alias)
			if alias != "" {
				plan.Aliases = appendUniqueFold(plan.Aliases, alias)
			}
		}
		lookup[strings.ToUpper(primary)] = key
		for _, alias := range plan.Aliases {
			lookup[strings.ToUpper(strings.TrimRight(alias, "."))] = key
		}
	}
	for _, event := range castSource.Events {
		if event.Kind == EventCharacterTableRow {
			primary, aliases := ParseCastName(event.Name)
			add(primary, aliases)
		}
	}
	for _, event := range doc.Events {
		if event.Kind != EventCharacter {
			continue
		}
		for _, member := range cueMembers(event.Name) {
			if _, ok := lookup[strings.ToUpper(member)]; !ok {
				add(member, nil)
			}
		}
	}
	for index := 0; index < len(doc.Events); index++ {
		event := doc.Events[index]
		switch event.Kind {
		case EventCharacter:
			universal := collectiveActor(event.Name)
			members := map[string]bool{}
			for _, member := range cueMembers(event.Name) {
				if key := lookup[strings.ToUpper(member)]; key != "" {
					members[key] = true
				}
			}
			for key, actor := range actors {
				if universal || members[key] {
					actor.Selected[index] = true
					for dialogue := index + 1; dialogue < len(doc.Events) && doc.Events[dialogue].Kind == EventDialogue; dialogue++ {
						actor.Selected[dialogue] = true
					}
				}
			}
		case EventStageDirection:
			universal := containsActorToken(event.Text, "ALL") || containsActorToken(event.Text, "EVERYONE")
			for _, actor := range actors {
				selected := universal || containsActorToken(event.Text, actor.Primary)
				for _, alias := range actor.Aliases {
					selected = selected || containsActorToken(event.Text, strings.TrimRight(alias, "."))
				}
				if selected {
					actor.Selected[index] = true
				}
			}
		}
	}
	plans := make([]ActorPlan, 0, len(actors))
	for _, actor := range actors {
		plans = append(plans, *actor)
	}
	sort.Slice(plans, func(i, j int) bool {
		left, right := strings.ToUpper(plans[i].Primary), strings.ToUpper(plans[j].Primary)
		if left == right {
			return plans[i].Primary < plans[j].Primary
		}
		return left < right
	})
	return plans, nil
}

var cueSeparatorRE = regexp.MustCompile(`(?i)\s*(?:,|&|\band\b)\s*`)

func cueMembers(cue string) []string {
	cue = strings.TrimSpace(cue)
	if cue == "" || collectiveActor(cue) {
		return nil
	}
	parts := cueSeparatorRE.Split(cue, -1)
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" && !collectiveActor(part) {
			result = append(result, part)
		}
	}
	return result
}

func collectiveActor(value string) bool {
	value = strings.ToUpper(strings.TrimSpace(value))
	return value == "ALL" || value == "EVERYONE"
}

func containsActorToken(text, name string) bool {
	name = strings.TrimSpace(name)
	if name == "" {
		return false
	}
	pattern := `(?i)(?:^|[^\p{L}\p{M}\p{N}])` + regexp.QuoteMeta(name) + `(?:[^\p{L}\p{M}\p{N}]|$)`
	return regexp.MustCompile(pattern).MatchString(text)
}

func appendUniqueFold(values []string, value string) []string {
	for _, current := range values {
		if strings.EqualFold(current, value) {
			return values
		}
	}
	return append(values, value)
}
