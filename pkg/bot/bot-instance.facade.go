package bot

type Input interface {
	GetMessage() string
	GetName() (string, string)
	GetUserId() int64
	GetPhoto() string
	GetVideo() string
	GetVoice() string
	GetPoll() *Poll
}

type Reply interface {
	SendStr(string)
	SendButtons(string, ButtonLayout)
	SendInlineButtons(string, []string, []string)
	SendPhoto(string)
	SendVideo(string)
	SendVoice(string)
	SendPoll(string, []string)
}

type BotReactions interface {
	OpenDialog(*ForwardData)
}

type Action interface {
	Run(Msg, BotReactions)
}

type Msg interface {
	Reply
	Input
}

type BotFactory interface {
	NewBot(string) (BotInstance, error)
}

type BotInstance interface {
	OnStart(func(Msg))
	OnText(func(Msg))
	OnPhoto(func(Msg))
	OnVideo(func(Msg))
	OnVoice(func(Msg))
	OnPoll(func(Msg))
	OnCallback(func(Msg))
	Start()
}

type Poll struct {
	Question string
	Options  []string
}
