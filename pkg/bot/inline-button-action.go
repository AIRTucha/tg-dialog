package bot

type inlineButtonAction struct {
	caption       string
	buttonTexts   []string
	callbackDatas []string
}

func (action inlineButtonAction) Run(reply Msg, _ BotReactions) {
	reply.SendInlineButtons(action.caption, action.buttonTexts, action.callbackDatas)
}

// NewInlineButtonAction creates an action that sends inline buttons with the
// given texts and callback data.
func NewInlineButtonAction(buttonTexts []string, callbackDatas []string, caption string) *inlineButtonAction {
	return &inlineButtonAction{caption: caption, buttonTexts: buttonTexts, callbackDatas: callbackDatas}
}
