package model

// TemplateLibrary stores server-side Xray templates keyed by stable IDs.
type TemplateLibrary struct {
	Xray       []NamedTemplate `json:"xray"`
	ActiveXray string          `json:"activeXray"`
}

type NamedTemplate struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Content string `json:"content"`
}

func FindTemplate(entries []NamedTemplate, id string) (NamedTemplate, bool) {
	for _, entry := range entries {
		if entry.ID == id {
			return entry, true
		}
	}
	return NamedTemplate{}, false
}
