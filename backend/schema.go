package siplicity

import (
	"bytes"

	pb "github.com/sipli-city/siplicity/protogen/siplicityv1"
)

type Schema struct {
	Namespace string
	Name      string
	Fields    []Schema
}

func makeMeta(ns string, ss Schema) *pb.Metadata {
	thisNS := ns
	if ss.Namespace != "" {
		thisNS = ss.Namespace
	}
	ret := &pb.Metadata{Field: &pb.Field{Namespace: thisNS, Name: ss.Name}}
	if len(ss.Fields) > 0 {
		ret.Children = make([]*pb.Metadata, len(ss.Fields))
		for i, v := range ss.Fields {
			ret.Children[i] = makeMeta(thisNS, v)
		}
	}
	return ret
}

func (ss Schema) toMetadata() []*pb.Metadata {
	if len(ss.Fields) == 0 || ss.Name == "" {
		return []*pb.Metadata{makeMeta("", ss)}
	}
	m := makeMeta("", ss)
	return m.Children
}

func (ss Schema) Apply(s Store) {
	schema := s.Get(SCHEMA)
	schema.Metadata = append(schema.Metadata, ss.toMetadata()...)
}

var AGRkMS = Schema{
	Namespace: "AGRkMS",
	Fields: []Schema{
		//"File Path",
		{Name: "Identifier"},
		{Name: "Creator"},
		{Name: "Date Created"},
		{Name: "Title"},
		{Name: "Protective Marking"},
		{Name: "Disposal Class"},
		//"Format",
		{Name: "Rights"},
		//"Integrity Check",
	},
}

func preprocess(in []byte) []byte {
	var arrDepth int
	var objDepth int
	var inString bool
	strBuf := &bytes.Buffer{}
	out := &bytes.Buffer{}
	for _, c := range in {
		if c == '"' {
			if inString {
				inString = false
				out.WriteString("{ Name = \"")
				strBuf.WriteTo(out)
				out.WriteString("\" }")
			} else {
				if arrDepth > objDepth {
					inString = true
				} else {
					out.WriteByte(c)
				}
			}
			continue
		}
		if inString {
			strBuf.WriteByte(c)
			continue
		}
		switch c {
		case '[':
			arrDepth += 1
		case '{':
			objDepth += 1
		case ']':
			arrDepth -= 1
		case '}':
			objDepth -= 1
		}
		out.WriteByte(c)
	}
	return out.Bytes()
}
