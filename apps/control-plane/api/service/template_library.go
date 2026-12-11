package service

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"trojan-panel/model"

	"trojan-panel/model/constant"
)

var ErrInvalidTemplateLibrary = errors.New("invalid template library")
var templateIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

func validateTemplateLibrary(library, previous model.TemplateLibrary) error {
	if len(library.Xray) > 16 {
		return fmt.Errorf("%w: at most 16 additional Xray templates", ErrInvalidTemplateLibrary)
	}
	seen := map[string]bool{"default": true}
	for _, t := range library.Xray {
		if seen[t.ID] || !templateIDPattern.MatchString(t.ID) || strings.TrimSpace(t.Name) == "" || utf8.RuneCountInString(t.Name) > 32 || len(t.Content) > 10240 {
			return fmt.Errorf("%w: invalid Xray template ID, name or length", ErrInvalidTemplateLibrary)
		}
		seen[t.ID] = true
		if old, found := model.FindTemplate(previous.Xray, t.ID); !found || old.Content != t.Content {
			if err := validateXrayShape(t.Content); err != nil {
				return fmt.Errorf("%w: %s: %v", ErrInvalidTemplateLibrary, t.Name, err)
			}
		}
	}
	if _, err := activeXrayTemplate(library, ""); err != nil {
		return fmt.Errorf("%w: unknown active Xray template", ErrInvalidTemplateLibrary)
	}
	return nil
}

func nodeServerTemplate(nodeType uint) (string, error) {
	if nodeType != constant.Xray {
		return "", nil
	}
	name := constant.SystemName
	system, err := SelectSystemByName(&name)
	if err != nil {
		return "", err
	}
	return activeXrayTemplate(system.TemplateLibrary, system.XrayTemplate)
}

func activeXrayTemplate(library model.TemplateLibrary, fallback string) (string, error) {
	if library.ActiveXray == "" || library.ActiveXray == "default" {
		return fallback, nil
	}
	if t, ok := model.FindTemplate(library.Xray, library.ActiveXray); ok {
		return t.Content, nil
	}
	return "", errors.New(constant.ValidateFailed)
}
