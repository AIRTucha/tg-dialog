package bot

import (
	"fmt"
	"log"

	"github.com/airtucha/tg-dialog.git/pkg/bot/session"
	"github.com/airtucha/tg-dialog.git/utils"
)

// BotManager representation of dependencies for CMDUI implementation of UiFacade interface
type BotManager struct {
	sessionStore session.SessionStore[any]
	botFactory   BotFactory
	startTopic   *utils.PubSub[*ForwardData]
}

func (tg *BotManager) OpenDialog(forwardData *ForwardData) {
	tg.startTopic.Pub(forwardData)
}

func createUserSessionTokenFromMsg(msg Msg, token string) string {
	return CreateUserSessionToken(msg.GetUserId(), token)
}

func CreateUserSessionToken(userId int64, token string) string {
	return fmt.Sprintf("%v-%v", token, userId)
}

func (tg *BotManager) Listen(token string, botName string, onStart func(msg Input) []Action, dialogsMap map[string]AnyDialog) error {
	bot, err := tg.botFactory.NewBot(token)
	if err != nil {
		return err
	}

	bot.OnStart(func(msg Msg) {
		actionList := onStart(msg)

		for _, action := range actionList {
			action.Run(msg, tg)
		}
	})

	tg.startTopic.Sub(func(newTopic *ForwardData) {
		dialog := dialogsMap[newTopic.Topic]
		userSessionToken := createUserSessionTokenFromMsg(newTopic.Msg, token)
		if dialog != nil {
			res := dialog.OnStart(newTopic.Msg, newTopic.session)
			actions, topic, ctx := tg.processStep(newTopic.Msg, res, newTopic.Topic, dialogsMap)

			if topic == "" {
				if err := tg.sessionStore.Delete(userSessionToken); err != nil {
					log.Printf("sessionStore.Delete: %v", err)
					return
				}
			} else {
				if err := tg.sessionStore.Set(userSessionToken, session.NewSession[any](topic, ctx)); err != nil {
					log.Printf("sessionStore.Set: %v", err)
					return
				}
			}

			for _, action := range actions {
				action.Run(newTopic.Msg, tg)
			}
		}
	})
	handler := func(m Msg, invoke func(AnyDialog, Msg, any) StepResult[any]) {
		userSessionToken := createUserSessionTokenFromMsg(m, token)
		discussionSession, err := tg.sessionStore.Get(userSessionToken)
		if err != nil {
			log.Printf("sessionStore.Get: %v", err)
			return
		}

		if discussionSession == nil {
			for _, action := range onStart(m) {
				action.Run(m, tg)
			}
			return
		}

		topic := discussionSession.Topic
		dialog := dialogsMap[topic]
		if dialog == nil {
			return
		}

		res := invoke(dialog, m, discussionSession.Context)
		actions, newTopic, ctx := tg.processStep(m, res, topic, dialogsMap)

		if newTopic == "" {
			if err := tg.sessionStore.Delete(userSessionToken); err != nil {
				log.Printf("sessionStore.Delete: %v", err)
				return
			}
		} else {
			if err := tg.sessionStore.Set(userSessionToken, session.NewSession[any](newTopic, ctx)); err != nil {
				log.Printf("sessionStore.Set: %v", err)
				return
			}
		}

		for _, action := range actions {
			action.Run(m, tg)
		}
	}

	bot.OnText(func(m Msg) {
		handler(m, func(d AnyDialog, msg Msg, ctx any) StepResult[any] { return d.OnText(msg, ctx) })
	})
	bot.OnPhoto(func(m Msg) {
		handler(m, func(d AnyDialog, msg Msg, ctx any) StepResult[any] { return d.OnPhoto(msg, ctx) })
	})
	bot.OnVideo(func(m Msg) {
		handler(m, func(d AnyDialog, msg Msg, ctx any) StepResult[any] { return d.OnVideo(msg, ctx) })
	})
	bot.OnVoice(func(m Msg) {
		handler(m, func(d AnyDialog, msg Msg, ctx any) StepResult[any] { return d.OnVoice(msg, ctx) })
	})
	bot.OnPoll(func(m Msg) {
		handler(m, func(d AnyDialog, msg Msg, ctx any) StepResult[any] { return d.OnPoll(msg, ctx) })
	})
	bot.OnCallback(func(m Msg) {
		handler(m, func(d AnyDialog, msg Msg, ctx any) StepResult[any] { return d.OnCallback(msg, ctx) })
	})

	bot.Start()
	return nil
}

// NewBotManagerService constructs a BotManager using the provided botFactory
// and sessionStore.
func NewBotManagerService(
	botFactory BotFactory,
	sessionStore session.SessionStore[any],
) *BotManager {
	return &BotManager{sessionStore, botFactory, utils.NewPubSub[*ForwardData]()}
}

// processStep executes side effects, handles dialog transitions and
// aggregates actions to run. It returns collected actions, the final
// dialog topic and context.
func (tg *BotManager) processStep(msg Msg, res StepResult[any], topic string, dialogsMap map[string]AnyDialog) ([]Action, string, any) {
	actions := []Action{}
	ctx := res.Context
	currentTopic := topic

	for {
		for _, se := range res.SideEffects {
			if err := se(ctx); err != nil {
				log.Println(err)
				return nil, currentTopic, ctx
			}
		}

		actions = append(actions, res.Actions...)

		if res.Next == "" {
			return actions, currentTopic, ctx
		}

		currentTopic = res.Next
		nextDialog := dialogsMap[currentTopic]
		if nextDialog == nil {
			return actions, currentTopic, ctx
		}

		res = nextDialog.OnStart(msg, ctx)
		ctx = res.Context
	}
}
