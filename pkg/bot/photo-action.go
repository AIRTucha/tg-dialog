package bot

type photoAction struct {
	photoID string
}

func (action photoAction) Run(reply Msg, _ BotReactions) {
	reply.SendPhoto(action.photoID)
}

// NewPhotoAction creates an action that sends a photo by its identifier.
func NewPhotoAction(photoID string) *photoAction {
	return &photoAction{photoID}
}
