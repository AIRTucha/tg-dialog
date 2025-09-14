package bot

import (
	"github.com/airtucha/tg-dialog.git/pkg/bot/session"
	"github.com/airtucha/tg-dialog.git/pkg/exceptions"
)

// NewBotManager creates a BotManager with a session store configured via
// session.StoreConfig. This allows selecting different backends such as
// memory or file.
func NewBotManager(
	botFactory BotFactory,
	cfg session.StoreConfig,
) (*BotManager, exceptions.BotError) {
	store, err := session.NewStore[any](cfg)
	if err != nil {
		return nil, err
	}
	return NewBotManagerService(botFactory, store), nil
}
