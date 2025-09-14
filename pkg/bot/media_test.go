package bot_test

import (
	"testing"

	"github.com/airtucha/tg-dialog.git/pkg/bot"
	"github.com/airtucha/tg-dialog.git/pkg/bot/session"
	"github.com/airtucha/tg-dialog.git/pkg/bottest"
)

type mockDialog struct {
	photoCalled    bool
	videoCalled    bool
	voiceCalled    bool
	pollCalled     bool
	callbackCalled bool
}

func (d *mockDialog) OnText(bot.Input, any) bot.StepResult[any]  { return bot.StepResult[any]{} }
func (d *mockDialog) OnStart(bot.Input, any) bot.StepResult[any] { return bot.StepResult[any]{} }
func (d *mockDialog) OnPhoto(bot.Input, any) bot.StepResult[any] {
	d.photoCalled = true
	return bot.StepResult[any]{Actions: []bot.Action{bot.NewPhotoAction("replyPhoto")}}
}
func (d *mockDialog) OnVideo(bot.Input, any) bot.StepResult[any] {
	d.videoCalled = true
	return bot.StepResult[any]{Actions: []bot.Action{bot.NewVideoAction("replyVideo")}}
}
func (d *mockDialog) OnVoice(bot.Input, any) bot.StepResult[any] {
	d.voiceCalled = true
	return bot.StepResult[any]{Actions: []bot.Action{bot.NewVoiceAction("replyVoice")}}
}
func (d *mockDialog) OnPoll(bot.Input, any) bot.StepResult[any] {
	d.pollCalled = true
	return bot.StepResult[any]{Actions: []bot.Action{bot.NewPollAction("replyQuestion", []string{"a", "b"})}}
}

func (d *mockDialog) OnCallback(bot.Input, any) bot.StepResult[any] { return bot.StepResult[any]{} }

func TestBotManagerHandlesPhoto(t *testing.T) {
	manager, fb, store := bottest.NewTestManager()

	token := "token"
	userID := int64(1)
	key := bot.CreateUserSessionToken(userID, token)
	store.Set(key, session.NewSession[any]("topic", nil))

	dialog := &mockDialog{}
	dialogs := map[string]bot.AnyDialog{"topic": dialog}

	if err := manager.Listen(token, "bot", func(msg bot.Input) []bot.Action { return nil }, dialogs); err != nil {
		t.Fatalf("Listen returned error: %v", err)
	}

	msg := &bottest.MockMsg{UserID: userID, PhotoID: "inputPhoto"}
	fb.TriggerPhoto(msg)

	if !dialog.photoCalled {
		t.Fatalf("dialog OnPhoto not called")
	}

	if msg.SentPhoto != "replyPhoto" {
		t.Fatalf("expected replyPhoto, got %v", msg.SentPhoto)
	}
}

func TestBotManagerHandlesVideo(t *testing.T) {
	manager, fb, store := bottest.NewTestManager()

	token := "token"
	userID := int64(2)
	key := bot.CreateUserSessionToken(userID, token)
	store.Set(key, session.NewSession[any]("topic", nil))

	dialog := &mockDialog{}
	dialogs := map[string]bot.AnyDialog{"topic": dialog}

	if err := manager.Listen(token, "bot", func(msg bot.Input) []bot.Action { return nil }, dialogs); err != nil {
		t.Fatalf("Listen returned error: %v", err)
	}

	msg := &bottest.MockMsg{UserID: userID, VideoID: "inputVideo"}
	fb.TriggerVideo(msg)

	if !dialog.videoCalled {
		t.Fatalf("dialog OnVideo not called")
	}

	if msg.SentVideo != "replyVideo" {
		t.Fatalf("expected replyVideo, got %v", msg.SentVideo)
	}
}

func TestBotManagerHandlesVoice(t *testing.T) {
	manager, fb, store := bottest.NewTestManager()

	token := "token"
	userID := int64(3)
	key := bot.CreateUserSessionToken(userID, token)
	store.Set(key, session.NewSession[any]("topic", nil))

	dialog := &mockDialog{}
	dialogs := map[string]bot.AnyDialog{"topic": dialog}

	if err := manager.Listen(token, "bot", func(msg bot.Input) []bot.Action { return nil }, dialogs); err != nil {
		t.Fatalf("Listen returned error: %v", err)
	}

	msg := &bottest.MockMsg{UserID: userID, VoiceID: "inputVoice"}
	fb.TriggerVoice(msg)

	if !dialog.voiceCalled {
		t.Fatalf("dialog OnVoice not called")
	}

	if msg.SentVoice != "replyVoice" {
		t.Fatalf("expected replyVoice, got %v", msg.SentVoice)
	}
}

func TestBotManagerHandlesPoll(t *testing.T) {
	manager, fb, store := bottest.NewTestManager()

	token := "token"
	userID := int64(4)
	key := bot.CreateUserSessionToken(userID, token)
	store.Set(key, session.NewSession[any]("topic", nil))

	dialog := &mockDialog{}
	dialogs := map[string]bot.AnyDialog{"topic": dialog}

	if err := manager.Listen(token, "bot", func(msg bot.Input) []bot.Action { return nil }, dialogs); err != nil {
		t.Fatalf("Listen returned error: %v", err)
	}

	msg := &bottest.MockMsg{UserID: userID, PollQ: "inputQ", PollOpts: []string{"1", "2"}}
	fb.TriggerPoll(msg)

	if !dialog.pollCalled {
		t.Fatalf("dialog OnPoll not called")
	}

	if msg.SentPollQ != "replyQuestion" {
		t.Fatalf("expected replyQuestion, got %v", msg.SentPollQ)
	}

	if len(msg.SentPollO) != 2 || msg.SentPollO[0] != "a" || msg.SentPollO[1] != "b" {
		t.Fatalf("unexpected poll options %v", msg.SentPollO)
	}
}
