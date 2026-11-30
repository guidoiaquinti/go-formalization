namespace GoLean.Html.Template

/-- The fields read by Go 1.27.0 html/template/template.go:328–330
and text/template/template.go:48–50. Go strings are lists of bytes. -/
structure TextTemplate where
  name : List UInt8

structure Template where
  text : Option TextTemplate

/-- An absent result represents a nil-pointer panic. -/
def templateName (receiver : Option Template) : Option (List UInt8) :=
  receiver.bind fun outer => outer.text.map TextTemplate.name

theorem templateName_preserves_bytes (name : List UInt8) :
    templateName (some ⟨some ⟨name⟩⟩) = some name := rfl

theorem templateName_nil :
    templateName none = none := rfl

theorem templateName_missing_text :
    templateName (some ⟨none⟩) = none := rfl

end GoLean.Html.Template
