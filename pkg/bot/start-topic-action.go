package bot

type startDialogAction struct {
	topic   string
	session any
}

func (action startDialogAction) Run(reply Msg, bot BotReactions) {
	bot.OpenDialog(NewForwardData(action.topic, reply, action.session))
}

// NewStartDialogAction creates an action that opens a dialog for the provided
// topic and session.
func NewStartDialogAction(topic string, session any) *startDialogAction {
	return &startDialogAction{topic, session}
}
