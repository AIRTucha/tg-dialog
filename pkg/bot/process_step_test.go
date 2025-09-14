package bot

import (
	"bytes"
	"errors"
	"log"
	"os"
	"strings"
	"testing"
)

type recordDialog struct{ log *[]string }

func (d recordDialog) OnText(Input, any) StepResult[any] { return StepResult[any]{} }
func (d recordDialog) OnStart(_ Input, ctx any) StepResult[any] {
	*d.log = append(*d.log, "startB")
	return StepResult[any]{Actions: []Action{NewTextAction("fromB")}, Context: ctx}
}
func (d recordDialog) OnPhoto(Input, any) StepResult[any]    { return StepResult[any]{} }
func (d recordDialog) OnVideo(Input, any) StepResult[any]    { return StepResult[any]{} }
func (d recordDialog) OnVoice(Input, any) StepResult[any]    { return StepResult[any]{} }
func (d recordDialog) OnPoll(Input, any) StepResult[any]     { return StepResult[any]{} }
func (d recordDialog) OnCallback(Input, any) StepResult[any] { return StepResult[any]{} }

type stubMsg struct{}

func (stubMsg) GetMessage() string                           { return "" }
func (stubMsg) GetName() (string, string)                    { return "", "" }
func (stubMsg) GetUserId() int64                             { return 0 }
func (stubMsg) GetPhoto() string                             { return "" }
func (stubMsg) GetVideo() string                             { return "" }
func (stubMsg) GetVoice() string                             { return "" }
func (stubMsg) GetPoll() *Poll                               { return nil }
func (stubMsg) SendStr(string)                               {}
func (stubMsg) SendButtons(string, ButtonLayout)             {}
func (stubMsg) SendInlineButtons(string, []string, []string) {}
func (stubMsg) SendPhoto(string)                             {}
func (stubMsg) SendVideo(string)                             {}
func (stubMsg) SendVoice(string)                             {}
func (stubMsg) SendPoll(string, []string)                    {}

func TestProcessStepTransitionsAndSideEffects(t *testing.T) {
	var order []string
	mgr := &BotManager{}
	msg := stubMsg{}
	dialogs := map[string]AnyDialog{"b": recordDialog{log: &order}}

	res := StepResult[any]{
		Actions: []Action{NewTextAction("fromA")},
		Context: "ctx",
		Next:    "b",
		SideEffects: []SideEffectAction{
			func(ctx any) error { order = append(order, "side"); return nil },
		},
	}

	actions, topic, ctx := mgr.processStep(msg, res, "a", dialogs)

	if len(order) != 2 || order[0] != "side" || order[1] != "startB" {
		t.Fatalf("unexpected execution order %v", order)
	}
	if topic != "b" {
		t.Fatalf("expected topic b, got %v", topic)
	}
	if ctx != "ctx" {
		t.Fatalf("expected ctx preserved, got %v", ctx)
	}
	if len(actions) != 2 {
		t.Fatalf("expected two actions, got %d", len(actions))
	}
}

func TestProcessStepLogsSideEffectError(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	mgr := &BotManager{}
	msg := stubMsg{}
	res := StepResult[any]{
		SideEffects: []SideEffectAction{
			func(any) error { return errors.New("boom") },
		},
	}

	mgr.processStep(msg, res, "a", nil)

	if !strings.Contains(buf.String(), "boom") {
		t.Fatalf("expected logged error, got %q", buf.String())
	}
}

func TestProcessStepStopsAfterSideEffectError(t *testing.T) {
	var executed []string
	mgr := &BotManager{}
	msg := stubMsg{}
	res := StepResult[any]{
		Actions: []Action{NewTextAction("action")},
		SideEffects: []SideEffectAction{
			func(any) error {
				executed = append(executed, "first")
				return errors.New("fail")
			},
			func(any) error {
				executed = append(executed, "second")
				return nil
			},
		},
	}

	actions, topic, ctx := mgr.processStep(msg, res, "a", nil)

	if len(executed) != 1 || executed[0] != "first" {
		t.Fatalf("expected only first side effect to run, got %v", executed)
	}
	if len(actions) != 0 {
		t.Fatalf("expected no actions, got %d", len(actions))
	}
	if topic != "a" {
		t.Fatalf("expected topic unchanged, got %v", topic)
	}
	if ctx != nil {
		t.Fatalf("expected ctx nil, got %v", ctx)
	}
}
