//go:build telebot

package bot

import (
	"time"

	tele "gopkg.in/telebot.v3"
)

type req struct {
	ctx tele.Context
	bot *tele.Bot
}

type textReq struct {
	text string
	req
}

type photoReq struct {
	caption string
	photoID string
	req
}

type videoReq struct {
	caption string
	videoID string
	req
}

type voiceReq struct {
	caption string
	voiceID string
	req
}

type pollReq struct {
	question string
	options  []string
	req
}

type callbackReq struct {
	data string
	req
}

func (req *req) GetUserId() int64 {
	return req.ctx.Message().Sender.ID
}

func (req *req) GetName() (string, string) {
	sender := req.ctx.Message().Sender
	return sender.FirstName, sender.LastName
}

func (req *req) GetPhoto() string {
	return ""
}

func (req *req) GetVideo() string {
	return ""
}

func (req *req) GetVoice() string {
	return ""
}

func (req *req) GetPoll() *Poll {
	return nil
}

func (req *textReq) GetMessage() string {
	return req.text
}

func (req *photoReq) GetMessage() string {
	return req.caption
}

func (req *photoReq) GetPhoto() string {
	return req.photoID
}

func (req *photoReq) GetVideo() string {
	return ""
}

func (req *videoReq) GetMessage() string {
	return req.caption
}

func (req *videoReq) GetPhoto() string {
	return ""
}

func (req *videoReq) GetVideo() string {
	return req.videoID
}

func (req *voiceReq) GetMessage() string {
	return req.caption
}

func (req *voiceReq) GetVoice() string {
	return req.voiceID
}

func (req *pollReq) GetMessage() string {
	return req.question
}

func (req *pollReq) GetPoll() *Poll {
	return &Poll{Question: req.question, Options: req.options}
}

func (req *callbackReq) GetMessage() string {
	return req.data
}

func (req *callbackReq) GetUserId() int64 {
	return req.ctx.Sender().ID
}

func (req *callbackReq) GetName() (string, string) {
	sender := req.ctx.Sender()
	return sender.FirstName, sender.LastName
}

func (req *req) SendStr(str string) {
	req.ctx.Send(str)
}

func (req *req) SendButtons(caption string, layout ButtonLayout) {
	menu := &tele.ReplyMarkup{ResizeKeyboard: true}

	var rows []tele.Row
	for _, row := range layout {
		var btns []tele.Btn
		for _, text := range row {
			btns = append(btns, menu.Text(text))
		}
		rows = append(rows, menu.Row(btns...))
	}
	menu.Reply(rows...)
	req.ctx.Send(caption, menu)
}

func (req *req) SendInlineButtons(caption string, buttonTexts []string, callbackData []string) {
	menu := &tele.ReplyMarkup{}
	var buttons []tele.Row
	for i, text := range buttonTexts {
		if i < len(callbackData) {
			btn := menu.Data(text, callbackData[i])
			buttons = append(buttons, menu.Row(btn))
		}
	}
	menu.Inline(buttons...)
	req.ctx.Send(caption, menu)
}

func (req *req) SendPhoto(photoID string) {
	req.ctx.Send(&tele.Photo{File: tele.File{FileID: photoID}})
}

func (req *req) SendVideo(videoID string) {
	req.ctx.Send(&tele.Video{File: tele.File{FileID: videoID}})
}

func (req *req) SendVoice(voiceID string) {
	req.ctx.Send(&tele.Voice{File: tele.File{FileID: voiceID}})
}

func (req *req) SendPoll(question string, options []string) {
	poll := &tele.Poll{Question: question}
	poll.AddOptions(options...)
	req.ctx.Send(poll)
}

type TgBotInstanceFactory struct{}

func (factory *TgBotInstanceFactory) NewBot(token string) (BotInstance, error) {

	bot, err := tele.NewBot(tele.Settings{
		Token:  token,
		Poller: &tele.LongPoller{Timeout: 10 * time.Second},
	})
	if err != nil {
		return nil, err
	}
	return &TgBotInstance{bot}, nil

}

// NewTgBotInstanceFactory creates a factory for Telegram bot instances.
func NewTgBotInstanceFactory() *TgBotInstanceFactory {
	return &TgBotInstanceFactory{}
}

// TgBotInstanceAdapter implements Bot Proxy for TG
type TgBotInstance struct {
	bot *tele.Bot
}

func (bot *TgBotInstance) OnText(handler func(Msg)) {
	bot.bot.Handle(tele.OnText, func(c tele.Context) error {
		m := c.Message()
		handler(&textReq{
			text: m.Text,
			req: req{
				ctx: c,
				bot: bot.bot,
			},
		})
		return nil
	})
}

func (bot *TgBotInstance) OnStart(handler func(Msg)) {
	bot.bot.Handle("/start", func(c tele.Context) error {
		m := c.Message()
		handler(&textReq{
			text: m.Text,
			req: req{
				ctx: c,
				bot: bot.bot,
			},
		})
		return nil
	})
}

func (bot *TgBotInstance) OnPhoto(handler func(Msg)) {
	bot.bot.Handle(tele.OnPhoto, func(c tele.Context) error {
		m := c.Message()
		handler(&photoReq{
			caption: m.Caption,
			photoID: m.Photo.FileID,
			req: req{
				ctx: c,
				bot: bot.bot,
			},
		})
		return nil
	})
}

func (bot *TgBotInstance) OnVideo(handler func(Msg)) {
	bot.bot.Handle(tele.OnVideo, func(c tele.Context) error {
		m := c.Message()
		handler(&videoReq{
			caption: m.Caption,
			videoID: m.Video.FileID,
			req: req{
				ctx: c,
				bot: bot.bot,
			},
		})
		return nil
	})
}

func (bot *TgBotInstance) OnVoice(handler func(Msg)) {
	bot.bot.Handle(tele.OnVoice, func(c tele.Context) error {
		m := c.Message()
		handler(&voiceReq{
			caption: m.Caption,
			voiceID: m.Voice.FileID,
			req: req{
				ctx: c,
				bot: bot.bot,
			},
		})
		return nil
	})
}

func (bot *TgBotInstance) OnPoll(handler func(Msg)) {
	bot.bot.Handle(tele.OnPoll, func(c tele.Context) error {
		m := c.Message()
		var opts []string
		if m.Poll != nil {
			for _, o := range m.Poll.Options {
				opts = append(opts, o.Text)
			}
		}
		handler(&pollReq{
			question: m.Poll.Question,
			options:  opts,
			req: req{
				ctx: c,
				bot: bot.bot,
			},
		})
		return nil
	})
}

func (bot *TgBotInstance) OnCallback(handler func(Msg)) {
	bot.bot.Handle(tele.OnCallback, func(c tele.Context) error {
		handler(&callbackReq{
			data: c.Data(),
			req: req{
				ctx: c,
				bot: bot.bot,
			},
		})
		return c.Respond()
	})
}

func (bot *TgBotInstance) Start() {
	bot.bot.Start()
}
