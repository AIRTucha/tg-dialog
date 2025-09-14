package bot

type voiceAction struct {
	voiceID string
}

func (action voiceAction) Run(reply Msg, _ BotReactions) {
	reply.SendVoice(action.voiceID)
}

// NewVoiceAction creates an action that sends a voice message by its identifier.
func NewVoiceAction(voiceID string) *voiceAction {
	return &voiceAction{voiceID}
}
