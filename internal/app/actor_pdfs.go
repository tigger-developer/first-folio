// ABOUTME: Declares the W085 actor-copy rendering and batch-publication boundary.
// ABOUTME: Production planning follows after the test-code checkpoint.
package app

import (
	"fmt"

	"github.com/tigger-developer/first-folio/internal/config"
	"github.com/tigger-developer/first-folio/internal/play"
)

type actorOutput struct {
	Actor play.ActorPlan
	Path  string
}

type actorProjection struct {
	Primary string
	Plan    *play.ActorPlan
}

func planActorOutputs(string, string, []play.ActorPlan, bool) ([]actorOutput, error) {
	return nil, fmt.Errorf("character PDF output planning is not implemented")
}

func renderPlayTypstForActor(play.Document, config.Config, play.Format, actorProjection) (string, error) {
	return "", fmt.Errorf("character PDF rendering is not implemented")
}
