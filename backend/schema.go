package siplicity

import pb "github.com/sipli-city/siplicity/protogen/siplicityv1"

type Schema interface {
	Apply(s Store)
}

type simpleSchema struct {
	namespace string
	terms     []string
}

func (ss *simpleSchema) Apply(s Store) {
	fields := make([]*pb.Metadata, len(ss.terms))
	for i, v := range ss.terms {
		fields[i] = &pb.Metadata{Field: &pb.Field{Namespace: ss.namespace, Name: v}}
	}
	schema := s.Get(SCHEMA)
	schema.Metadata = append(schema.Metadata, fields...)
}

var AGRkMS = simpleSchema{
	namespace: "AGRkMS",
	terms: []string{
		//"File Path",
		"Identifier",
		"Creator",
		"Date Created",
		"Title",
		"Protective Marking",
		"Disposal Class",
		//"Format",
		"Rights",
		//"Integrity Check",
	},
}
