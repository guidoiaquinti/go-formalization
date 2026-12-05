import GoLean.Go.Doc.Comment.DefaultURL

namespace GoLean.Go.Doc.Comment

structure DocLinkPrinter where
  base : List UInt8
  callback : Option (Option LinkTarget → Option (List UInt8))

/-- Go 1.27.0, src/go/doc/comment/print.go:72–77.
The first component records whether the callback was invoked, and none
in the second component represents a panic. The callback summary accounts
for its own result or panic once invoked with the unmodified link. -/
def docLinkURL (printer : Option DocLinkPrinter) (link : Option LinkTarget) :
    Bool × Option (List UInt8) :=
  match printer with
  | none => (false, none)
  | some p =>
    match p.callback with
    | some callback => (true, callback link)
    | none => (false, defaultURL link p.base)

theorem docLinkURL_nilPrinter (link : Option LinkTarget) :
    docLinkURL none link = (false, none) := rfl

theorem docLinkURL_callback (callback : Option LinkTarget → Option (List UInt8))
    (base : List UInt8) (link : Option LinkTarget) :
    docLinkURL (some ⟨base, some callback⟩) link = (true, callback link) := rfl

theorem docLinkURL_default (base : List UInt8) (link : Option LinkTarget) :
    docLinkURL (some ⟨base, none⟩) link = (false, defaultURL link base) := rfl

theorem docLinkURL_nilLink (base : List UInt8) :
    docLinkURL (some ⟨base, none⟩) none = (false, none) := rfl

end GoLean.Go.Doc.Comment
