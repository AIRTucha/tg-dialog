package bot

type videoAction struct {
	videoID string
}

func (action videoAction) Run(reply Msg, _ BotReactions) {
	reply.SendVideo(action.videoID)
}

// NewVideoAction creates an action that sends a video by its identifier.
func NewVideoAction(videoID string) *videoAction {
	return &videoAction{videoID}
}
