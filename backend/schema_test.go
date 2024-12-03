package siplicity

import (
	"testing"

	"github.com/pelletier/go-toml/v2"
)

const AGRkMS_test = `
namespace = "AGRkMS"
fields = [
	"Identifier",
	"Creator",
	"Date Created",
	"Title",
	"Protective Marking",
	"Disposal Class",
	"Rights"
]
`

func TestAGRkMS(t *testing.T) {
	tom := preprocess([]byte(AGRkMS_test))
	s := Schema{}
	toml.Unmarshal(tom, &s)
	if len(s.Fields) != 7 {
		t.Fatalf("expected 7 fields, got %s", string(tom))
	}
	if s.Namespace != "AGRkMS" {
		t.Fatal("wrong namespace")
	}
	if s.Fields[6].Name != "Rights" {
		t.Fatal("bad field name")
	}
}
