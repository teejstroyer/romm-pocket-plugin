package extismproto

// PluginMessage represents messages sent FROM the plugin TO the host (Pocket Sync / pupdate).
// Serde serialized as external tagged enums.
type PluginMessage struct {
	Choice *ChoiceMessage `json:"Choice,omitempty"`
	Text   *TextMessage   `json:"Text,omitempty"`
	Exit   *ExitMessage   `json:"Exit,omitempty"`
}

type ChoiceMessage struct {
	Name    string   `json:"name"`
	Prompt  string   `json:"prompt"`
	Options []string `json:"options"`
}

type TextMessage struct {
	Name        string `json:"name"`
	Prompt      string `json:"prompt"`
	Placeholder string `json:"placeholder"`
	Default     string `json:"default,omitempty"`
}

type ExitMessage struct {
	Message string `json:"message"`
	Success bool   `json:"success"`
}

// HostMessage represents responses FROM the host back into handle_response.
type HostMessage struct {
	Answer *AnswerPayload `json:"Answer,omitempty"`
	Kill   *struct{}      `json:"Kill,omitempty"`
}

type AnswerPayload struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}
