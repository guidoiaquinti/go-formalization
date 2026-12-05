package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"log"
)

func checkBytes(name string, copyBytes func([]byte) []byte) {
	if copyBytes(nil) != nil || copyBytes(make([]byte, 0, 4)) == nil {
		log.Fatalf("%s changed nilness", name)
	}
	storage := []byte{0x11, 0, 0xff, 0x80, 0x22}
	source := storage[1:4]
	copied := copyBytes(source)
	if !bytes.Equal(copied, []byte{0, 0xff, 0x80}) {
		log.Fatalf("%s copied %x", name, copied)
	}
	source[0] = 0x55
	copied[2] = 0x44
	if !bytes.Equal(copied, []byte{0, 0xff, 0x44}) ||
		!bytes.Equal(storage, []byte{0x11, 0x55, 0xff, 0x80, 0x22}) {
		log.Fatalf("%s shared mutable bytes: copy=%x storage=%x", name, copied, storage)
	}
}

func main() {
	checkBytes("Comment.Copy", func(b []byte) []byte { return xml.Comment(b).Copy() })
	checkBytes("Directive.Copy", func(b []byte) []byte { return xml.Directive(b).Copy() })
	checkBytes("ProcInst.Copy", func(b []byte) []byte {
		p := (xml.ProcInst{Target: "literal", Inst: b}).Copy()
		if p.Target != "literal" {
			log.Fatalf("ProcInst.Copy changed target to %q", p.Target)
		}
		return p.Inst
	})
	name := xml.Name{Space: "urn:fixture", Local: "root"}
	unset := xml.StartElement{Name: name}
	if copied := unset.Copy(); copied.Name != name || copied.Attr == nil || len(copied.Attr) != 0 {
		log.Fatalf("StartElement.Copy did not allocate an empty attribute slice: %+v", copied)
	}

	attr := xml.Attr{Name: xml.Name{Space: "urn:attr", Local: "key"}, Value: "value"}
	start := xml.StartElement{Name: name, Attr: []xml.Attr{attr}}
	end := start.End()
	copied := start.Copy()
	if end.Name != name || copied.Name != name || len(copied.Attr) != 1 || copied.Attr[0] != attr {
		log.Fatalf("StartElement methods changed the name or attributes: end=%+v copy=%+v", end, copied)
	}
	start.Name.Local, start.Attr[0].Value = "changed", "original only"
	copied.Attr[0].Name.Local = "copy only"
	if end.Name != name || copied.Attr[0].Value != attr.Value || start.Attr[0].Name != attr.Name {
		log.Fatal("StartElement methods failed to isolate value fields and attributes")
	}
	fmt.Println("Five XML token method controls passed")
}
