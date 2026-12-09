// ABOUTME: Declares semantic actor-copy planning at the parsed play boundary.
// ABOUTME: The W085 implementation follows its test-code checkpoint.
package play

import "fmt"

type ActorPlan struct {
	Primary  string
	Aliases  []string
	Selected map[int]bool
}

func BuildActorPlans(Document) ([]ActorPlan, error) {
	return nil, fmt.Errorf("character PDF actor planning is not implemented")
}
