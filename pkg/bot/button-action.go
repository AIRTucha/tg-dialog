package bot

type buttonAction struct {
	caption string
	layout  ButtonLayout
}

func (action buttonAction) Run(reply Msg, _ BotReactions) {
	reply.SendButtons(action.caption, action.layout)
}

// NewButtonAction creates an action that sends buttons with the provided
// layout and caption.
func NewButtonAction(layout ButtonLayout, caption string) *buttonAction {
	return &buttonAction{caption, layout}
}
