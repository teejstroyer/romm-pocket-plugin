package extismproto

import "encoding/json"

// PluginMessage represents messages sent FROM the plugin TO the host (Pocket Sync / pupdate).
// Serde serialized as external tagged enums.
// - Text: {"Text": {"name": "...", "query": "..."}}
// - Choice: {"Choice": {"name": "...", "query": "...", "choices": ["..."]}}
// - Exit: "Exit"
type PluginMessage struct {
	Choice *ChoiceMessage `json:"Choice,omitempty"`
	Text   *TextMessage   `json:"Text,omitempty"`
	Exit   *ExitMessage   `json:"Exit,omitempty"`
}

type ChoiceMessage struct {
	Name    string   `json:"name"`
	Query   string   `json:"query"`
	Prompt  string   `json:"prompt,omitempty"`
	Choices []string `json:"choices"`
	Options []string `json:"options,omitempty"`
}

type TextMessage struct {
	Name        string `json:"name"`
	Query       string `json:"query"`
	Prompt      string `json:"prompt,omitempty"`
	Placeholder string `json:"placeholder,omitempty"`
	Default     string `json:"default,omitempty"`
}

type ExitMessage struct {
	Message string `json:"message,omitempty"`
	Success bool   `json:"success,omitempty"`
}

func (m PluginMessage) MarshalJSON() ([]byte, error) {
	if m.Exit != nil {
		return []byte(`"Exit"`), nil
	}
	if m.Text != nil {
		t := *m.Text
		if t.Query == "" && t.Prompt != "" {
			t.Query = t.Prompt
		}
		if t.Prompt == "" && t.Query != "" {
			t.Prompt = t.Query
		}
		type textAlias TextMessage
		return json.Marshal(map[string]textAlias{"Text": textAlias(t)})
	}
	if m.Choice != nil {
		c := *m.Choice
		if c.Query == "" && c.Prompt != "" {
			c.Query = c.Prompt
		}
		if c.Prompt == "" && c.Query != "" {
			c.Prompt = c.Query
		}
		if len(c.Choices) == 0 && len(c.Options) > 0 {
			c.Choices = c.Options
		}
		if len(c.Options) == 0 && len(c.Choices) > 0 {
			c.Options = c.Choices
		}
		type choiceAlias ChoiceMessage
		return json.Marshal(map[string]choiceAlias{"Choice": choiceAlias(c)})
	}
	return []byte(`"Exit"`), nil
}

// HostMessage represents responses FROM the host back into handle_response.
// In Serde:
// - Answer: {"Answer": {"name": "...", "value": "..."}}
// - Kill: "Kill"
type HostMessage struct {
	Answer *AnswerPayload `json:"Answer,omitempty"`
	Kill   *struct{}      `json:"Kill,omitempty"`
}

type AnswerPayload struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

func (h *HostMessage) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		if s == "Kill" {
			h.Kill = &struct{}{}
			return nil
		}
	}
	type alias HostMessage
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*h = HostMessage(a)
	return nil
}
