package bot_test

import (
	"bytes"
	"errors"
	"log"
	"os"
	"strings"
	"testing"

	bot "github.com/airtucha/tg-dialog.git/pkg/bot"
	"github.com/airtucha/tg-dialog.git/pkg/bot/session"
	"github.com/airtucha/tg-dialog.git/pkg/bottest"
	"github.com/airtucha/tg-dialog.git/pkg/exceptions"
)

type errStore struct {
	getErr    error
	setErr    error
	deleteErr error
	sess      *session.Session[any]
}

func (s *errStore) Get(string) (*session.Session[any], exceptions.BotError) {
	if s.getErr != nil {
		return nil, exceptions.NewSystemError(s.getErr)
	}
	return s.sess, nil
}

func (s *errStore) Set(_ string, val *session.Session[any]) exceptions.BotError {
	if s.setErr != nil {
		return exceptions.NewSystemError(s.setErr)
	}
	s.sess = val
	return nil
}

func (s *errStore) Delete(string) exceptions.BotError {
	if s.deleteErr != nil {
		return exceptions.NewSystemError(s.deleteErr)
	}
	s.sess = nil
	return nil
}

type testFactory struct{ bot bot.BotInstance }

func (f testFactory) NewBot(string) (bot.BotInstance, error) { return f.bot, nil }

type noopDialog struct{}

func (noopDialog) OnText(bot.Input, any) bot.StepResult[any]     { return bot.StepResult[any]{} }
func (noopDialog) OnStart(bot.Input, any) bot.StepResult[any]    { return bot.StepResult[any]{} }
func (noopDialog) OnPhoto(bot.Input, any) bot.StepResult[any]    { return bot.StepResult[any]{} }
func (noopDialog) OnVideo(bot.Input, any) bot.StepResult[any]    { return bot.StepResult[any]{} }
func (noopDialog) OnVoice(bot.Input, any) bot.StepResult[any]    { return bot.StepResult[any]{} }
func (noopDialog) OnPoll(bot.Input, any) bot.StepResult[any]     { return bot.StepResult[any]{} }
func (noopDialog) OnCallback(bot.Input, any) bot.StepResult[any] { return bot.StepResult[any]{} }

type actionDialog struct{}

func (actionDialog) OnText(bot.Input, any) bot.StepResult[any] {
	return bot.StepResult[any]{Actions: []bot.Action{bot.NewTextAction("dlg")}}
}
func (actionDialog) OnStart(bot.Input, any) bot.StepResult[any]    { return bot.StepResult[any]{} }
func (actionDialog) OnPhoto(bot.Input, any) bot.StepResult[any]    { return bot.StepResult[any]{} }
func (actionDialog) OnVideo(bot.Input, any) bot.StepResult[any]    { return bot.StepResult[any]{} }
func (actionDialog) OnVoice(bot.Input, any) bot.StepResult[any]    { return bot.StepResult[any]{} }
func (actionDialog) OnPoll(bot.Input, any) bot.StepResult[any]     { return bot.StepResult[any]{} }
func (actionDialog) OnCallback(bot.Input, any) bot.StepResult[any] { return bot.StepResult[any]{} }

func TestBotManagerLogsSessionStoreGetError(t *testing.T) {
	fb := &bottest.FakeBot{}
	store := &errStore{getErr: errors.New("get boom")}
	mgr := bot.NewBotManagerService(testFactory{fb}, store)

	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	msg := &bottest.MockMsg{UserID: 1}
	mgr.Listen("t", "", func(bot.Input) []bot.Action {
		return []bot.Action{bot.NewTextAction("hi")}
	}, map[string]bot.AnyDialog{})

	fb.TriggerText(msg)

	if msg.SentText != "" {
		t.Fatalf("expected no action execution, got %q", msg.SentText)
	}
	if !strings.Contains(buf.String(), "get boom") {
		t.Fatalf("expected log to contain error, got %q", buf.String())
	}
}

func TestBotManagerLogsSessionStoreSetError(t *testing.T) {
	fb := &bottest.FakeBot{}
	store := &errStore{
		sess:   session.NewSession[any]("topic", nil),
		setErr: errors.New("set boom"),
	}
	mgr := bot.NewBotManagerService(testFactory{fb}, store)

	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	dialogs := map[string]bot.AnyDialog{"topic": actionDialog{}}
	mgr.Listen("t", "", func(bot.Input) []bot.Action { return nil }, dialogs)

	msg := &bottest.MockMsg{UserID: 1}
	fb.TriggerText(msg)

	if msg.SentText != "" {
		t.Fatalf("expected no action execution, got %q", msg.SentText)
	}
	if !strings.Contains(buf.String(), "set boom") {
		t.Fatalf("expected log to contain error, got %q", buf.String())
	}
}

type actionStartDialog struct{}

func (actionStartDialog) OnStart(bot.Input, any) bot.StepResult[any] {
	return bot.StepResult[any]{Actions: []bot.Action{bot.NewTextAction("dlg")}}
}
func (actionStartDialog) OnText(bot.Input, any) bot.StepResult[any]     { return bot.StepResult[any]{} }
func (actionStartDialog) OnPhoto(bot.Input, any) bot.StepResult[any]    { return bot.StepResult[any]{} }
func (actionStartDialog) OnVideo(bot.Input, any) bot.StepResult[any]    { return bot.StepResult[any]{} }
func (actionStartDialog) OnVoice(bot.Input, any) bot.StepResult[any]    { return bot.StepResult[any]{} }
func (actionStartDialog) OnPoll(bot.Input, any) bot.StepResult[any]     { return bot.StepResult[any]{} }
func (actionStartDialog) OnCallback(bot.Input, any) bot.StepResult[any] { return bot.StepResult[any]{} }

func TestBotManagerLogsSessionStoreDeleteError(t *testing.T) {
	fb := &bottest.FakeBot{}
	store := &errStore{
		sess:      session.NewSession[any]("", nil),
		deleteErr: errors.New("delete boom"),
	}
	mgr := bot.NewBotManagerService(testFactory{fb}, store)

	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	dialogs := map[string]bot.AnyDialog{"": actionDialog{}}
	mgr.Listen("t", "", func(bot.Input) []bot.Action { return nil }, dialogs)

	msg := &bottest.MockMsg{UserID: 1}
	fb.TriggerText(msg)

	if msg.SentText != "" {
		t.Fatalf("expected no action execution, got %q", msg.SentText)
	}
	if !strings.Contains(buf.String(), "delete boom") {
		t.Fatalf("expected log to contain error, got %q", buf.String())
	}
}

func TestBotManagerLogsSessionStoreDeleteErrorOnStart(t *testing.T) {
	fb := &bottest.FakeBot{}
	store := &errStore{deleteErr: errors.New("delete boom")}
	mgr := bot.NewBotManagerService(testFactory{fb}, store)

	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	dialogs := map[string]bot.AnyDialog{"": actionStartDialog{}}
	mgr.Listen("t", "", func(bot.Input) []bot.Action { return nil }, dialogs)

	msg := &bottest.MockMsg{UserID: 1}
	mgr.OpenDialog(bot.NewForwardData("", msg, nil))

	if msg.SentText != "" {
		t.Fatalf("expected no action execution, got %q", msg.SentText)
	}
	if !strings.Contains(buf.String(), "delete boom") {
		t.Fatalf("expected log to contain error, got %q", buf.String())
	}
}
