package bot_test

import (
	"testing"

	"github.com/airtucha/tg-dialog.git/pkg/bot"
	"github.com/airtucha/tg-dialog.git/pkg/bottest"
)

// checkoutDialog asks for an item and hands off to confirmDialog.
type checkoutDialog struct{}

func (checkoutDialog) OnStart(bot.Input, string) bot.StepResult[string] {
	return bot.StepResult[string]{
		Actions: []bot.Action{bot.NewTextAction("What item would you like to buy?")},
		Context: "",
	}
}

func (checkoutDialog) OnText(m bot.Input, _ string) bot.StepResult[string] {
	item := m.GetMessage()
	return bot.StepResult[string]{Context: item}.NextDialog("confirm")
}

func (checkoutDialog) OnPhoto(bot.Input, string) bot.StepResult[string] {
	return bot.StepResult[string]{}
}

func (checkoutDialog) OnVideo(bot.Input, string) bot.StepResult[string] {
	return bot.StepResult[string]{}
}

func (checkoutDialog) OnVoice(bot.Input, string) bot.StepResult[string] {
	return bot.StepResult[string]{}
}

func (checkoutDialog) OnPoll(bot.Input, string) bot.StepResult[string] {
	return bot.StepResult[string]{}
}

func (checkoutDialog) OnCallback(bot.Input, string) bot.StepResult[string] {
	return bot.StepResult[string]{}
}

// confirmDialog shows Yes/No and returns to checkout.
type confirmDialog struct{}

func (confirmDialog) OnStart(_ bot.Input, item string) bot.StepResult[string] {
	actions := []bot.Action{bot.NewButtonAction(bot.NewSingleRowLayout("Yes", "No"), "Order "+item+"?")}
	return bot.StepResult[string]{Actions: actions, Context: item}
}

func (confirmDialog) OnText(m bot.Input, item string) bot.StepResult[string] {
	var action bot.Action
	if m.GetMessage() == "Yes" {
		action = bot.NewTextAction("Order placed for " + item)
	} else {
		action = bot.NewTextAction("Cancelled.")
	}
	return bot.StepResult[string]{Actions: []bot.Action{action}}.NextDialog("checkout")
}

func (confirmDialog) OnPhoto(bot.Input, string) bot.StepResult[string] {
	return bot.StepResult[string]{}
}

func (confirmDialog) OnVideo(bot.Input, string) bot.StepResult[string] {
	return bot.StepResult[string]{}
}

func (confirmDialog) OnVoice(bot.Input, string) bot.StepResult[string] {
	return bot.StepResult[string]{}
}

func (confirmDialog) OnPoll(bot.Input, string) bot.StepResult[string] {
	return bot.StepResult[string]{}
}

func (confirmDialog) OnCallback(bot.Input, string) bot.StepResult[string] {
	return bot.StepResult[string]{}
}

func TestConfirmationFlowReturnsToCheckout(t *testing.T) {
	mgr, fb, store := bottest.NewTestManager()
	token := "t"
	dialogs := map[string]bot.AnyDialog{
		"checkout": bot.WrapDialog[string](checkoutDialog{}),
		"confirm":  bot.WrapDialog[string](confirmDialog{}),
	}
	if err := mgr.Listen(token, "bot", func(msg bot.Input) []bot.Action {
		return []bot.Action{bot.NewStartDialogAction("checkout", "")}
	}, dialogs); err != nil {
		t.Fatalf("Listen returned error: %v", err)
	}

	user := &bottest.MockMsg{UserID: 1}
	fb.TriggerStart(user)
	if user.SentText != "What item would you like to buy?" {
		t.Fatalf("unexpected first prompt %v", user.SentText)
	}

	user.Message = "Book"
	fb.TriggerText(user)
	if user.SentButtons != "Order Book?" {
		t.Fatalf("expected confirmation, got %v", user.SentButtons)
	}

	user.Message = "Yes"
	fb.TriggerText(user)
	if user.SentText != "What item would you like to buy?" {
		t.Fatalf("expected checkout prompt again, got %v", user.SentText)
	}

	key := bot.CreateUserSessionToken(user.UserID, token)
	sess, _ := store.Get(key)
	if sess.Topic != "checkout" {
		t.Fatalf("expected to return to checkout, got %v", sess.Topic)
	}
}
