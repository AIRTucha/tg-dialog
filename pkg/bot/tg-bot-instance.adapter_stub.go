//go:build !telebot

package bot

import "fmt"

type TgBotInstanceFactory struct{}

func (factory *TgBotInstanceFactory) NewBot(token string) (BotInstance, error) {
	return nil, fmt.Errorf("telegram support is disabled; build with -tags telebot")
}

// NewTgBotInstanceFactory creates a factory for Telegram bot instances.
func NewTgBotInstanceFactory() *TgBotInstanceFactory {
	return &TgBotInstanceFactory{}
}
