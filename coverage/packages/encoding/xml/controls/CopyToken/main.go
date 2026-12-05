package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"log"
)

func checkCopy(name string, input xml.Token, project func(xml.Token) []byte) {
	source, copied := project(input), project(xml.CopyToken(input))
	if !bytes.Equal(copied, []byte{0, 0x80, 0xff}) {
		log.Fatalf("%s copied %x", name, copied)
	}
	source[0], copied[2] = 0x11, 0x22
	if !bytes.Equal(source, []byte{0x11, 0x80, 0xff}) || !bytes.Equal(copied, []byte{0, 0x80, 0x22}) {
		log.Fatalf("%s copy shares bytes: %x %x", name, source, copied)
	}
}

func main() {
	checkCopy("CharData", xml.CharData{0, 0x80, 0xff}, func(t xml.Token) []byte { return t.(xml.CharData) })
	checkCopy("Comment", xml.Comment{0, 0x80, 0xff}, func(t xml.Token) []byte { return t.(xml.Comment) })
	checkCopy("Directive", xml.Directive{0, 0x80, 0xff}, func(t xml.Token) []byte { return t.(xml.Directive) })
	checkCopy("ProcInst", xml.ProcInst{Target: "fixture", Inst: []byte{0, 0x80, 0xff}}, func(t xml.Token) []byte {
		p := t.(xml.ProcInst)
		if p.Target != "fixture" {
			log.Fatalf("unexpected processing instruction target %q", p.Target)
		}
		return p.Inst
	})
	name := xml.Name{Space: "urn:fixture", Local: "root"}
	start := xml.StartElement{Name: name, Attr: []xml.Attr{{Value: "source"}}}
	copied := xml.CopyToken(start).(xml.StartElement)
	copied.Attr[0].Value = "copy"
	if copied.Name != name || start.Attr[0].Value != "source" {
		log.Fatal("start element copy lost the name or shared attributes")
	}
	if xml.CopyToken(xml.Comment(nil)).(xml.Comment) != nil || xml.CopyToken(nil) != nil {
		log.Fatal("CopyToken changed typed or untyped nil")
	}

	end := xml.EndElement{Name: name}
	if xml.CopyToken(end) != end || xml.CopyToken(&start) != &start {
		log.Fatal("CopyToken changed a default value or a pointer to a copied token type")
	}
	var absent *xml.Comment
	if xml.CopyToken(absent) != absent {
		log.Fatal("CopyToken changed a typed nil pointer")
	}
	type namedSlice []byte
	custom := namedSlice{1, 2}
	xml.CopyToken(custom).(namedSlice)[0] = 3
	if custom[0] != 3 {
		log.Fatal("CopyToken copied an arbitrary named slice instead of passing it through")
	}
	fmt.Println("CopyToken controls passed for five copying types and default pass-through")
}
