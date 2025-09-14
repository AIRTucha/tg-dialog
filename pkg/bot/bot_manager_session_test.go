package bot_test

import (
	"testing"

	bot "github.com/airtucha/tg-dialog.git/pkg/bot"
	"github.com/airtucha/tg-dialog.git/pkg/bot/session"
	"github.com/airtucha/tg-dialog.git/pkg/bottest"
)

// finishDialog immediately ends after processing a message.
type finishDialog struct{}

func (finishDialog) OnText(bot.Input, any) bot.StepResult[any] {
	return bot.StepResult[any]{Actions: []bot.Action{bot.NewTextAction("done")}}
}
func (finishDialog) OnStart(bot.Input, any) bot.StepResult[any]    { return bot.StepResult[any]{} }
func (finishDialog) OnPhoto(bot.Input, any) bot.StepResult[any]    { return bot.StepResult[any]{} }
func (finishDialog) OnVideo(bot.Input, any) bot.StepResult[any]    { return bot.StepResult[any]{} }
func (finishDialog) OnVoice(bot.Input, any) bot.StepResult[any]    { return bot.StepResult[any]{} }
func (finishDialog) OnPoll(bot.Input, any) bot.StepResult[any]     { return bot.StepResult[any]{} }
func (finishDialog) OnCallback(bot.Input, any) bot.StepResult[any] { return bot.StepResult[any]{} }

// finishStartDialog ends immediately when started via OpenDialog.
type finishStartDialog struct{}

func (finishStartDialog) OnStart(bot.Input, any) bot.StepResult[any] {
	return bot.StepResult[any]{Actions: []bot.Action{bot.NewTextAction("started")}}
}
func (finishStartDialog) OnText(bot.Input, any) bot.StepResult[any]     { return bot.StepResult[any]{} }
func (finishStartDialog) OnPhoto(bot.Input, any) bot.StepResult[any]    { return bot.StepResult[any]{} }
func (finishStartDialog) OnVideo(bot.Input, any) bot.StepResult[any]    { return bot.StepResult[any]{} }
func (finishStartDialog) OnVoice(bot.Input, any) bot.StepResult[any]    { return bot.StepResult[any]{} }
func (finishStartDialog) OnPoll(bot.Input, any) bot.StepResult[any]     { return bot.StepResult[any]{} }
func (finishStartDialog) OnCallback(bot.Input, any) bot.StepResult[any] { return bot.StepResult[any]{} }

func TestSessionDeletedWhenDialogFinishes(t *testing.T) {
	mgr, fb, store := bottest.NewTestManager()
	dialogs := map[string]bot.AnyDialog{"": finishDialog{}}
	if err := mgr.Listen("t", "", func(bot.Input) []bot.Action { return nil }, dialogs); err != nil {
		t.Fatalf("Listen returned error: %v", err)
	}

	userID := int64(1)
	sessToken := bot.CreateUserSessionToken(userID, "t")
	if err := store.Set(sessToken, session.NewSession[any]("", nil)); err != nil {
		t.Fatalf("session.Set: %v", err)
	}

	msg := &bottest.MockMsg{UserID: userID}
	fb.TriggerText(msg)

	if msg.SentText != "done" {
		t.Fatalf("expected dialog action to run, got %q", msg.SentText)
	}

	if sess, err := store.Get(sessToken); err == nil || sess != nil {
		t.Fatalf("expected session to be deleted, got %v, err=%v", sess, err)
	}
}

func TestSessionDeletedAfterOpenDialogFinishes(t *testing.T) {
	mgr, _, store := bottest.NewTestManager()
	dialogs := map[string]bot.AnyDialog{"": finishStartDialog{}}
	if err := mgr.Listen("t", "", func(bot.Input) []bot.Action { return nil }, dialogs); err != nil {
		t.Fatalf("Listen returned error: %v", err)
	}

	userID := int64(2)
	sessToken := bot.CreateUserSessionToken(userID, "t")
	if err := store.Set(sessToken, session.NewSession[any]("topic", nil)); err != nil {
		t.Fatalf("session.Set: %v", err)
	}
	msg := &bottest.MockMsg{UserID: userID}
	mgr.OpenDialog(bot.NewForwardData("", msg, nil))

	if msg.SentText != "started" {
		t.Fatalf("expected dialog start action to run, got %q", msg.SentText)
	}

	if sess, err := store.Get(sessToken); err == nil || sess != nil {
		t.Fatalf("expected session to be deleted, got %v, err=%v", sess, err)
	}
}
