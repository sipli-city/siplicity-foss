package siplicity

import (
	"bytes"
	"encoding/csv"
	"strings"

	pb "github.com/sipli-city/siplicity/protogen/siplicityv1"
)

func NAA(filter string, store Store) error {
	info := store.PutChild(OUTPUT_GRAPH, &pb.GetRecordResponse{Typ: pb.RecordType_RECORD_TYPE_VIRTUAL_FILE, Path: "naa.csv"}, pb.GraphType_GRAPH_TYPE_OUTPUT)
	store.PutContents(info, naaManifestContents(info, store))
	return nil
}

func naaManifestContents(l int32, s Store) *naaContents {
	return &naaContents{
		loc: l,
		s:   s,
		buf: &bytes.Buffer{},
	}
}

type naaContents struct {
	ready bool
	loc   int32
	s     Store
	buf   *bytes.Buffer
}

func (m *naaContents) Read(p []byte) (int, error) {
	if m.ready {
		return m.buf.Read(p)
	}
	cw := csv.NewWriter(m.buf)
	cw.Write([]string{
		"File Path",
		"Identifier",
		"Creator",
		"Date Created",
		"Title",
		"Protective Marking",
		"Disposal Class",
		"Format",
		"Rights",
		"Integrity Check",
	})
	err := m.s.Walk(m.s.Parent(pb.GraphType_GRAPH_TYPE_OUTPUT, m.loc), pb.GraphType_GRAPH_TYPE_OUTPUT, writeNAAContents(cw))
	if err != nil {
		return 0, err
	}
	cw.Flush()
	m.ready = true
	return m.buf.Read(p)
}

const idfield = "uuidv4"

var fixityalgo = "SHA512"

var agrkmsNS = "AGRkMS"

var pronomNS = "pronom"

func writeNAAContents(cw *csv.Writer) walkFunc {
	closure_paths := make([]string, 0, 5)

	return func(rec *pb.GetRecordResponse, id int32, depth int) error {
		switch rec.Typ {
		case pb.RecordType_RECORD_TYPE_DIRECTORY, pb.RecordType_RECORD_TYPE_VIRTUAL_DIRECTORY:
			base := outputName(rec)
			if depth < len(closure_paths) {
				closure_paths[depth] = base
			} else {
				closure_paths = append(closure_paths, base)
			}
		case pb.RecordType_RECORD_TYPE_VIRTUAL_FILE:
			// path := strings.Join(closure_paths[:depth], "/") + "/" + outputName(rec)
			// unimplemented - may need to hash the contents of the virtual file as presumably don't have the checksum
			// TODO: if implement, will need to make sure that can ignore self
		case pb.RecordType_RECORD_TYPE_FILE:
			path := strings.Join(closure_paths[:depth], "/") + "/" + outputName(rec)
			id := getValue(rec.Metadata, &pb.FieldPath{Entries: []*pb.FieldPath_Entry{{Name: idfield}}})
			creator := getValue(rec.Metadata, &pb.FieldPath{Entries: []*pb.FieldPath_Entry{{Namespace: &agrkmsNS, Name: "Creator"}}})
			created := getValue(rec.Metadata, &pb.FieldPath{Entries: []*pb.FieldPath_Entry{{Namespace: &agrkmsNS, Name: "Date Created"}}})
			if created == "" {
				created = getValue(rec.Metadata, &pb.FieldPath{Entries: []*pb.FieldPath_Entry{{Name: modifiedField}}})
			}
			title := getValue(rec.Metadata, &pb.FieldPath{Entries: []*pb.FieldPath_Entry{{Namespace: &agrkmsNS, Name: "Title"}}})
			if title == "" {
				title = outputName(rec)
			}
			marking := getValue(rec.Metadata, &pb.FieldPath{Entries: []*pb.FieldPath_Entry{{Namespace: &agrkmsNS, Name: "Protective Marking"}}})
			class := getValue(rec.Metadata, &pb.FieldPath{Entries: []*pb.FieldPath_Entry{{Namespace: &agrkmsNS, Name: "Disposal Class"}}})
			format := getValue(rec.Metadata, &pb.FieldPath{Entries: []*pb.FieldPath_Entry{{Namespace: &pronomNS, Name: "id"}}})
			rights := getValue(rec.Metadata, &pb.FieldPath{Entries: []*pb.FieldPath_Entry{{Namespace: &agrkmsNS, Name: "Rights"}}})
			fixity := getValue(rec.Metadata, &pb.FieldPath{Entries: []*pb.FieldPath_Entry{
				{Namespace: &siplNamespace, Name: "checksum", Contains: &pb.FieldPath_Entry{Name: "algorithm", Value: &fixityalgo}},
				{Namespace: &siplNamespace, Name: "hash"},
			}})
			cw.Write([]string{path, id, creator, created, title, marking, class, format, rights, fixity})
		}
		return nil
	}

}
