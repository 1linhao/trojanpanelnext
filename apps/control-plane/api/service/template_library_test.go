package service

import (
	"errors"
	"strings"
	"testing"
	"trojan-panel/model"
)

func TestTemplateLibraryValidation(t *testing.T) {
	entry := model.NamedTemplate{ID: "commute", Name: "通勤", Content: "{}"}
	library := func(id, name, content string) model.TemplateLibrary {
		return model.TemplateLibrary{Xray: []model.NamedTemplate{{ID: id, Name: name, Content: content}}}
	}
	for _, valid := range []model.TemplateLibrary{{}, library("one", "One", "{}"), {ActiveXray: "same-id", Xray: []model.NamedTemplate{{ID: "same-id", Name: "Work", Content: "{}"}}}} {
		if err := validateTemplateLibrary(valid, model.TemplateLibrary{}); err != nil {
			t.Fatal(err)
		}
	}
	for label, invalid := range map[string]model.TemplateLibrary{
		"reserved": library("default", "Valid", "{}"), "invalidID": library("a/b", "Valid", "{}"),
		"blankName": library("one", "  ", "{}"), "longName": library("one", strings.Repeat("名", 33), "{}"),
		"multipleDocuments": library("one", "Valid", "{}\n---\n{}"), "scalar": library("one", "Valid", "true"),
		"duplicateKeys": library("one", "Valid", "rules: []\nrules: []"), "long": library("one", "Valid", strings.Repeat("a", 10241)),
		"duplicate": {Xray: []model.NamedTemplate{entry, entry}}, "dangling": {ActiveXray: "deleted"},
		"logType":   {Xray: []model.NamedTemplate{{ID: "bad", Name: "Bad", Content: `{"log":"warning"}`}}},
		"jsonArray": {Xray: []model.NamedTemplate{{ID: "bad", Name: "Bad", Content: "[]"}}},
		"jsonNull":  {Xray: []model.NamedTemplate{{ID: "bad", Name: "Bad", Content: "null"}}},
	} {
		t.Run(label, func(t *testing.T) {
			if !errors.Is(validateTemplateLibrary(invalid, model.TemplateLibrary{}), ErrInvalidTemplateLibrary) {
				t.Fatal("accepted invalid library")
			}
		})
	}
}
