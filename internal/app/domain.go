package app

import (
	"fmt"
	"math/rand"
)

const ProjectSlug = "runbook-runner"
const ProjectName = "Runbook Runner"
const ProjectTagline = "Self-healing runbooks that execute the boring parts for you"
const ProjectDescription = "Define remediation steps, track execution progress, and mark services healed with an auditable event trail."
const ResourceName = "Runbook"

var Actions = []Action{
	{Key: "start", Label: "Start"},
	{Key: "advance", Label: "Advance"},
	{Key: "heal", Label: "Heal"},
	{Key: "fail", Label: "Fail"},
}

func Seed() []Item {
	return []Item{
		{Name: "restart-hot-pod", Owner: "platform", Fields: map[string]any{"trigger": "CrashLoopBackOff", "steps": 5, "completed": 0, "phase": "IDLE", "lastRunSec": 0}},
		{Name: "drain-bad-node", Owner: "platform", Fields: map[string]any{"trigger": "NodeNotReady", "steps": 4, "completed": 2, "phase": "RUNNING", "lastRunSec": 42}},
		{Name: "rotate-expired-cert", Owner: "security", Fields: map[string]any{"trigger": "cert.expiry<7d", "steps": 3, "completed": 3, "phase": "HEALED", "lastRunSec": 18}},
	}
}

func Defaults(it *Item) {
	if Num(it, "steps") == 0 {
		SetNum(it, "steps", 3)
	}
	if Str(it, "phase") == "" {
		SetStr(it, "phase", "IDLE")
	}
	if Str(it, "trigger") == "" {
		SetStr(it, "trigger", "manual")
	}
}

func Evaluate(it *Item) error {
	steps := Num(it, "steps")
	if steps <= 0 {
		steps = 1
		SetNum(it, "steps", steps)
	}
	completed := Clamp(Num(it, "completed"), 0, steps)
	SetNum(it, "completed", completed)
	progress := completed / steps * 100
	phase := Str(it, "phase")
	if phase == "" {
		phase = "IDLE"
		SetStr(it, "phase", phase)
	}
	it.Status = phase
	it.Score = Round(progress, 1)
	SetNum(it, "progressPct", Round(progress, 1))
	return nil
}

func Act(it *Item, action string) (string, error) {
	steps := Num(it, "steps")
	switch action {
	case "start":
		SetStr(it, "phase", "RUNNING")
		SetNum(it, "completed", 0)
		return "runbook started", nil
	case "advance":
		next := Clamp(Num(it, "completed")+1, 0, steps)
		SetNum(it, "completed", next)
		if next >= steps {
			SetStr(it, "phase", "HEALED")
		}
		return fmt.Sprintf("step %.0f/%.0f complete", next, steps), nil
	case "heal":
		SetNum(it, "completed", steps)
		SetStr(it, "phase", "HEALED")
		return "service marked healed", nil
	case "fail":
		SetStr(it, "phase", "FAILED")
		return "runbook failed", nil
	}
	return "", fmt.Errorf("unknown action %q", action)
}

func Simulate(it *Item) {
	if Str(it, "phase") == "RUNNING" {
		SetNum(it, "completed", Num(it, "completed")+1)
		if Num(it, "completed") >= Num(it, "steps") {
			SetStr(it, "phase", "HEALED")
		}
	} else if rand.Float64() < 0.4 {
		SetStr(it, "phase", "RUNNING")
		SetNum(it, "completed", 0)
	}
	SetNum(it, "lastRunSec", float64(10+rand.Intn(120)))
}

func Summary(items []Item) map[string]any {
	out := map[string]any{"total": len(items)}
	counts := map[string]int{}
	for _, it := range items {
		counts[it.Status]++
	}
	for k, v := range counts {
		out[k] = v
	}
	return out
}
