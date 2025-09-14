package bot_test

import (
	"reflect"
	"testing"

	"github.com/airtucha/tg-dialog.git/pkg/bot"
	"github.com/airtucha/tg-dialog.git/pkg/bottest"
)

// inlineMockMsg extends MockMsg to capture inline button calls.
type inlineMockMsg struct {
	bottest.MockMsg
	InlineCaption string
	InlineTexts   []string
	InlineData    []string
}

func (m *inlineMockMsg) SendInlineButtons(caption string, texts, data []string) {
	m.InlineCaption = caption
	m.InlineTexts = texts
	m.InlineData = data
}

// testDialog records callback invocations and updates context.
type testDialog struct {
	called bool
	data   string
}

func (d *testDialog) OnStart(_ bot.Input, _ string) bot.StepResult[string] {
	action := bot.NewInlineButtonAction([]string{"Press"}, []string{"data"}, "choose")
	return bot.StepResult[string]{Actions: []bot.Action{action}, Context: "start"}
}

func (d *testDialog) OnCallback(m bot.Input, _ string) bot.StepResult[string] {
	d.called = true
	d.data = m.GetMessage()
	action := bot.NewTextAction("clicked " + d.data)
	return bot.StepResult[string]{Actions: []bot.Action{action}, Context: "done"}
}

func (d *testDialog) OnText(bot.Input, string) bot.StepResult[string] {
	return bot.StepResult[string]{}
}
func (d *testDialog) OnPhoto(bot.Input, string) bot.StepResult[string] {
	return bot.StepResult[string]{}
}
func (d *testDialog) OnVideo(bot.Input, string) bot.StepResult[string] {
	return bot.StepResult[string]{}
}
func (d *testDialog) OnVoice(bot.Input, string) bot.StepResult[string] {
	return bot.StepResult[string]{}
}
func (d *testDialog) OnPoll(bot.Input, string) bot.StepResult[string] {
	return bot.StepResult[string]{}
}

func TestInlineButtonCallback(t *testing.T) {
	mgr, fb, store := bottest.NewTestManager()
	token := "t"
	d := &testDialog{}
	dialogs := map[string]bot.AnyDialog{"main": bot.WrapDialog[string](d)}

	mgr.Listen(token, "bot", func(bot.Input) []bot.Action {
		return []bot.Action{bot.NewStartDialogAction("main", "")}
	}, dialogs)

	user := &inlineMockMsg{MockMsg: bottest.MockMsg{UserID: 1}}
	fb.TriggerStart(user)

	if user.InlineCaption != "choose" {
		t.Fatalf("expected inline caption 'choose', got %v", user.InlineCaption)
	}
	if !reflect.DeepEqual(user.InlineTexts, []string{"Press"}) || !reflect.DeepEqual(user.InlineData, []string{"data"}) {
		t.Fatalf("unexpected inline button payload")
	}

	key := bot.CreateUserSessionToken(user.UserID, token)
	sess, _ := store.Get(key)
	if sess.Topic != "main" || sess.Context.(string) != "start" {
		t.Fatalf("session not initialized correctly: %v", sess)
	}

	if d.called || d.data != "" {
		t.Fatalf("callback invoked before trigger: %+v", d)
	}

	user.Message = "data"
	fb.TriggerCallback(user)

	if !d.called || d.data != "data" {
		t.Fatalf("callback not delivered: %+v", d)
	}
	if user.SentText != "clicked data" {
		t.Fatalf("action not executed, got %v", user.SentText)
	}
	sess, _ = store.Get(key)
	if sess.Topic != "main" || sess.Context.(string) != "done" {
		t.Fatalf("session not updated after callback: %v", sess)
	}
}
