package bot

type pollAction struct {
	question string
	options  []string
}

func (action pollAction) Run(reply Msg, _ BotReactions) {
	reply.SendPoll(action.question, action.options)
}

// NewPollAction creates an action that sends a poll with the given question
// and options.
func NewPollAction(question string, options []string) *pollAction {
	return &pollAction{question: question, options: options}
}
