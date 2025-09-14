package bot_test

import (
	"reflect"
	"testing"

	"github.com/airtucha/tg-dialog.git/pkg/bot"
	"github.com/airtucha/tg-dialog.git/pkg/bottest"
)

type mockReactions struct {
	opened *bot.ForwardData
}

func (m *mockReactions) OpenDialog(fd *bot.ForwardData) {
	m.opened = fd
}

func TestNewSingleRowLayout(t *testing.T) {
	layout := bot.NewSingleRowLayout("Yes", "No")
	expected := bot.ButtonLayout{{"Yes", "No"}}
	if !reflect.DeepEqual(layout, expected) {
		t.Fatalf("expected %v, got %v", expected, layout)
	}
}

func TestNewGridLayout(t *testing.T) {
	layout := bot.NewGridLayout(2, "1", "2", "3")
	expected := bot.ButtonLayout{{"1", "2"}, {"3"}}
	if !reflect.DeepEqual(layout, expected) {
		t.Fatalf("expected %v, got %v", expected, layout)
	}
}

func TestNewGridLayoutZeroCols(t *testing.T) {
	layout := bot.NewGridLayout(0, "a", "b")
	expected := bot.ButtonLayout{{"a", "b"}}
	if !reflect.DeepEqual(layout, expected) {
		t.Fatalf("expected %v, got %v", expected, layout)
	}
}

func TestTextActionRun(t *testing.T) {
	msg := &bottest.MockMsg{}
	action := bot.NewTextAction("hello")
	action.Run(msg, nil)
	if msg.SentText != "hello" {
		t.Fatalf("expected hello, got %v", msg.SentText)
	}
}

func TestButtonActionRun(t *testing.T) {
	msg := &bottest.MockMsg{}
	layout := bot.NewSingleRowLayout("A", "B")
	action := bot.NewButtonAction(layout, "choose")
	action.Run(msg, nil)
	if msg.SentButtons != "choose" {
		t.Fatalf("expected caption 'choose', got %v", msg.SentButtons)
	}
	if !reflect.DeepEqual(msg.SentButtonLayout, layout) {
		t.Fatalf("expected layout %v, got %v", layout, msg.SentButtonLayout)
	}
}

func TestStartDialogAction(t *testing.T) {
	msg := &bottest.MockMsg{}
	br := &mockReactions{}
	action := bot.NewStartDialogAction("topic", 123)
	action.Run(msg, br)
	if br.opened == nil {
		t.Fatalf("OpenDialog not called")
	}
	if br.opened.Topic != "topic" {
		t.Fatalf("expected topic 'topic', got %v", br.opened.Topic)
	}
	if br.opened.Msg != msg {
		t.Fatalf("expected same message instance")
	}
}

func TestCreateUserSessionToken(t *testing.T) {
	tok := bot.CreateUserSessionToken(42, "abc")
	if tok != "abc-42" {
		t.Fatalf("unexpected token %v", tok)
	}
}

func TestNewForwardData(t *testing.T) {
	msg := &bottest.MockMsg{}
	fd := bot.NewForwardData("next", msg, "session")
	if fd.Topic != "next" {
		t.Fatalf("expected topic next, got %v", fd.Topic)
	}
	if fd.Msg != msg {
		t.Fatalf("expected message reference stored")
	}
}
