package bottest

import (
	"github.com/airtucha/tg-dialog.git/pkg/bot"
	"github.com/airtucha/tg-dialog.git/pkg/bot/session"
)

// FakeBot implements bot.BotInstance for tests and allows triggering handlers.
type FakeBot struct {
	onStart    func(bot.Msg)
	onText     func(bot.Msg)
	onPhoto    func(bot.Msg)
	onVideo    func(bot.Msg)
	onVoice    func(bot.Msg)
	onPoll     func(bot.Msg)
	onCallback func(bot.Msg)
}

func (b *FakeBot) OnStart(h func(bot.Msg))    { b.onStart = h }
func (b *FakeBot) OnText(h func(bot.Msg))     { b.onText = h }
func (b *FakeBot) OnPhoto(h func(bot.Msg))    { b.onPhoto = h }
func (b *FakeBot) OnVideo(h func(bot.Msg))    { b.onVideo = h }
func (b *FakeBot) OnVoice(h func(bot.Msg))    { b.onVoice = h }
func (b *FakeBot) OnPoll(h func(bot.Msg))     { b.onPoll = h }
func (b *FakeBot) OnCallback(h func(bot.Msg)) { b.onCallback = h }
func (b *FakeBot) Start()                     {}

func (b *FakeBot) TriggerStart(m bot.Msg) {
	if b.onStart != nil {
		b.onStart(m)
	}
}
func (b *FakeBot) TriggerText(m bot.Msg) {
	if b.onText != nil {
		b.onText(m)
	}
}
func (b *FakeBot) TriggerPhoto(m bot.Msg) {
	if b.onPhoto != nil {
		b.onPhoto(m)
	}
}
func (b *FakeBot) TriggerVideo(m bot.Msg) {
	if b.onVideo != nil {
		b.onVideo(m)
	}
}
func (b *FakeBot) TriggerVoice(m bot.Msg) {
	if b.onVoice != nil {
		b.onVoice(m)
	}
}
func (b *FakeBot) TriggerPoll(m bot.Msg) {
	if b.onPoll != nil {
		b.onPoll(m)
	}
}
func (b *FakeBot) TriggerCallback(m bot.Msg) {
	if b.onCallback != nil {
		b.onCallback(m)
	}
}

type fakeFactory struct{ bot *FakeBot }

func (f fakeFactory) NewBot(string) (bot.BotInstance, error) { return f.bot, nil }

// NewTestManager creates a BotManager with a FakeBot and in-memory session store.
func NewTestManager() (*bot.BotManager, *FakeBot, session.SessionStore[any]) {
	fb := &FakeBot{}
	store := session.NewLocalSessionStore[any]()
	mgr := bot.NewBotManagerService(fakeFactory{fb}, store)
	return mgr, fb, store
}

// MockMsg captures bot interactions for assertions in tests.
type MockMsg struct {
	UserID   int64
	Message  string
	PhotoID  string
	VideoID  string
	VoiceID  string
	PollQ    string
	PollOpts []string

	SentText         string
	SentButtons      string
	SentButtonLayout bot.ButtonLayout
	SentPhoto        string
	SentVideo        string
	SentVoice        string
	SentPollQ        string
	SentPollO        []string
}

func (m *MockMsg) GetMessage() string        { return m.Message }
func (m *MockMsg) GetName() (string, string) { return "", "" }
func (m *MockMsg) GetUserId() int64          { return m.UserID }
func (m *MockMsg) GetPhoto() string          { return m.PhotoID }
func (m *MockMsg) GetVideo() string          { return m.VideoID }
func (m *MockMsg) GetVoice() string          { return m.VoiceID }
func (m *MockMsg) GetPoll() *bot.Poll        { return &bot.Poll{Question: m.PollQ, Options: m.PollOpts} }
func (m *MockMsg) SendStr(s string)          { m.SentText = s }
func (m *MockMsg) SendButtons(text string, layout bot.ButtonLayout) {
	m.SentButtons = text
	m.SentButtonLayout = layout
}
func (m *MockMsg) SendInlineButtons(string, []string, []string) {}
func (m *MockMsg) SendPhoto(id string)                          { m.SentPhoto = id }
func (m *MockMsg) SendVideo(id string)                          { m.SentVideo = id }
func (m *MockMsg) SendVoice(id string)                          { m.SentVoice = id }
func (m *MockMsg) SendPoll(q string, o []string)                { m.SentPollQ, m.SentPollO = q, o }
