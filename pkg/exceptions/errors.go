package exceptions

type BotError interface {
	OriginalError() error
	Error() string
}
