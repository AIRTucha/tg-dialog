package bot

type textAction struct {
	text string
}

func (action textAction) Run(reply Msg, _ BotReactions) {
	reply.SendStr(action.text)
}

// NewTextAction creates an action that sends plain text.
func NewTextAction(text string) *textAction {
	return &textAction{text}
}
