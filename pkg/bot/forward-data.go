package bot

// ForwardData carries topic and message information to start a dialog.
type ForwardData struct {
	Topic   string
	Msg     Msg
	session any
}

// NewForwardData creates a ForwardData structure.
func NewForwardData(topic string, msg Msg, session any) *ForwardData {
	return &ForwardData{topic, msg, session}
}
