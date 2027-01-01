package planlint_test

// R28: a step goal that cites a SEALED design artefact must say the artefact is the
// WHOLE page. The first Plan that did not produced the design inside the golden
// template's demo shell (customer17/demo-board, 2026-12-28): "match option-a's LOOK"
// read as styling and "the landing route" read as a route inside the template's app,
// and the template's own specs defended its chrome.
//
// (Uses the lintRuleSeverity helper defined in r26_r27_test.go.)

import "testing"

func r28Plan(goal string) string {
	return `apiVersion: agent.leartech.io/v1alpha1
kind: Plan
metadata:
  name: r28-probe
spec:
  paused: true
  steps:
    - name: ticker
      kind: pr
      agentType: leartech-agent-ng
      inputs:
        name: ticker
        repo: customer17/demo-board
        branch: feat/gbpusd-ticker
        goal: >-
          ` + goal + `
`
}

// A design-citing goal that only says "match the look" / "the landing route" — the
// exact failure — warns.
//
// proven-by: TestR28WarnsOnDesignGoalThatOnlySaysMatchTheLook
func TestR28WarnsOnDesignGoalThatOnlySaysMatchTheLook(t *testing.T) {
	isErr, isWarn := lintRuleSeverity(t, r28Plan(
		"DESIGN SOURCE — the SEALED design artefact. Fetch its files with "+
			"mcp__design__read_artifact_file (artifact_id=8e3f5bcf). "+
			"Match option-a's LOOK. Make the ticker the board's landing route."), "R28")
	if !isWarn {
		t.Errorf("R28 did not fire on a design-citing goal that never says the artefact is the whole page")
	}
	if isErr {
		t.Errorf("R28 fired as an error — goal prose is heuristic and must stay a warning")
	}
}

// The guidance's own sentence passes (or the same thing in other words).
//
// proven-by: TestR28QuietWhenTheGoalSaysWholePage
func TestR28QuietWhenTheGoalSaysWholePage(t *testing.T) {
	for name, goal := range map[string]string{
		"whole page": "DESIGN SOURCE — artifact_id=8e3f5bcf. THE ARTEFACT IS THE WHOLE PAGE: it replaces the template's placeholder landing and any template chrome the design does not show.",
		"whole screen": "Read the sealed artefact with mcp__design__read_artifact_file. " +
			"The artefact is the whole screen, shell included.",
		"replaces the placeholder": "artifact_id=8e3f5bcf; the artefact replaces the template's placeholder landing.",
	} {
		if _, isWarn := lintRuleSeverity(t, r28Plan(goal), "R28"); isWarn {
			t.Errorf("%s: R28 fired on a goal that names the whole page", name)
		}
	}
}

// A goal that cites no design artefact is silent — R28 keys on the artefact, not on
// the word "design".
//
// proven-by: TestR28QuietOnANonDesignGoal
func TestR28QuietOnANonDesignGoal(t *testing.T) {
	if _, isWarn := lintRuleSeverity(t, r28Plan(
		"Add GET /rates/gbp-usd to the service. Match the design of the existing handlers."), "R28"); isWarn {
		t.Errorf("R28 fired on a goal that cites no design artefact")
	}
}
