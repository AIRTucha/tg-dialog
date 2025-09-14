package bot_test

import (
	"testing"

	"github.com/airtucha/tg-dialog.git/pkg/bot"
	"github.com/airtucha/tg-dialog.git/pkg/bottest"
)

// mediaDialog sends photo and poll on start.
type mediaDialog struct{}

func (mediaDialog) OnStart(bot.Input, struct{}) bot.StepResult[struct{}] {
	actions := []bot.Action{
		bot.NewPhotoAction("photoID"),
		bot.NewPollAction("Favorite?", []string{"A", "B"}),
	}
	return bot.StepResult[struct{}]{Actions: actions, Context: struct{}{}}
}

func (mediaDialog) OnText(bot.Input, struct{}) bot.StepResult[struct{}] {
	return bot.StepResult[struct{}]{}
}

func (mediaDialog) OnPhoto(bot.Input, struct{}) bot.StepResult[struct{}] {
	return bot.StepResult[struct{}]{}
}

func (mediaDialog) OnVideo(bot.Input, struct{}) bot.StepResult[struct{}] {
	return bot.StepResult[struct{}]{}
}

func (mediaDialog) OnVoice(bot.Input, struct{}) bot.StepResult[struct{}] {
	return bot.StepResult[struct{}]{}
}

func (mediaDialog) OnPoll(bot.Input, struct{}) bot.StepResult[struct{}] {
	return bot.StepResult[struct{}]{}
}

func (mediaDialog) OnCallback(bot.Input, struct{}) bot.StepResult[struct{}] {
	return bot.StepResult[struct{}]{}
}

func TestDialogSendsMediaActions(t *testing.T) {
	mgr, fb, _ := bottest.NewTestManager()
	token := "tok"
	dialogs := map[string]bot.AnyDialog{"media": bot.WrapDialog[struct{}](mediaDialog{})}
	if err := mgr.Listen(token, "bot", func(msg bot.Input) []bot.Action {
		return []bot.Action{bot.NewStartDialogAction("media", struct{}{})}
	}, dialogs); err != nil {
		t.Fatalf("Listen returned error: %v", err)
	}

	user := &bottest.MockMsg{UserID: 5}
	fb.TriggerStart(user)

	if user.SentPhoto != "photoID" {
		t.Fatalf("expected photoID, got %v", user.SentPhoto)
	}
	if user.SentPollQ != "Favorite?" || len(user.SentPollO) != 2 {
		t.Fatalf("unexpected poll data %v %v", user.SentPollQ, user.SentPollO)
	}
}
