import GoLean.Encoding.Xml.CharDataCopy

namespace GoLean.Encoding.Xml

/-- xml.go:90–91, 109–110. The named slice conversions surrounding
    bytes.Clone preserve the same observable slice state as CharData.Copy. -/
def commentCopy (input : Data) : CopyState := charDataCopy input
def directiveCopy (input : Data) : CopyState := charDataCopy input

theorem commentCopy_spec (input : Data) (i j x y : Nat) :
    let state := commentCopy input
    state.original = input ∧ state.copied = input ∧
    (writeOriginal state i x).copied = input ∧ (writeCopy state j y).original = input := by
  simp [commentCopy, charDataCopy, writeOriginal, writeCopy, GoLean.Bytes.cloneBytes_contents]

theorem directiveCopy_spec (input : Data) (i j x y : Nat) :
    let state := directiveCopy input
    state.original = input ∧ state.copied = input ∧
    (writeOriginal state i x).copied = input ∧ (writeCopy state j y).original = input := by
  simp [directiveCopy, charDataCopy, writeOriginal, writeCopy, GoLean.Bytes.cloneBytes_contents]

structure ProcInst where
  target : String
  inst : Data

/-- xml.go:99–103. Clone the instruction bytes in a value copy,
    leaving the string field in place. -/
def procInstCopy (p : ProcInst) : ProcInst :=
  { p with inst := (charDataCopy p.inst).copied }

theorem procInstCopy_spec (p : ProcInst) (i j x y : Nat) :
    let q := procInstCopy p
    let state : CopyState := ⟨p.inst, q.inst⟩
    q.target = p.target ∧ q.inst = p.inst ∧
    (writeOriginal state i x).copied = p.inst ∧
    (writeCopy state j y).original = p.inst := by
  simp [procInstCopy, charDataCopy, writeOriginal, writeCopy, GoLean.Bytes.cloneBytes_contents]

structure Name where
  space : String
  localPart : String

structure Attr where
  name : Name
  value : String

structure StartElement where
  name : Name
  attrs : Option (List Attr)

structure EndElement where
  name : Name

/-- xml.go:68–71. Construct an EndElement from the start name alone. -/
def startElementEnd (e : StartElement) : EndElement := ⟨e.name⟩

theorem startElementEnd_spec (e : StartElement) (other : Option (List Attr)) :
    (startElementEnd e).name = e.name ∧
    (startElementEnd { e with attrs := other }).name = e.name := ⟨rfl, rfl⟩

/-- The allocated destination has one abstract slot per attribute.
    Copy fills each destination slot with the corresponding source value. -/
private def copyAttrs (dst : List Unit) (src : List Attr) : List Attr :=
  List.zipWith (fun _ value => value) dst src

private theorem copyAttrs_allocated (src : List Attr) :
    copyAttrs (List.replicate src.length ()) src = src := by
  induction src with
  | nil => rfl
  | cons a rest ih =>
    simp [copyAttrs, List.replicate_succ] at ih ⊢
    exact ih

/-- xml.go:60–66. Make a nonnil attribute slice of the source length,
    copy the attributes into it, and replace the old slice in the value. -/
def startElementCopy (e : StartElement) : StartElement :=
  let src := e.attrs.getD []
  let slots := List.replicate src.length ()
  { e with attrs := some (copyAttrs slots src) }

def writeAttr (e : StartElement) (i : Nat) (a : Attr) : StartElement :=
  { e with attrs := e.attrs.map (fun data => data.set i a) }

/-- Attribute views can each be updated independently. Strings inside an
    attribute are immutable Go values. -/
def attrViews (e q : StartElement) (i : Nat) (a : Attr) (writeToCopy : Bool) :
    StartElement × StartElement :=
  if writeToCopy then (e, writeAttr q i a) else (writeAttr e i a, q)

theorem startElementCopy_spec (e : StartElement) (i : Nat) (a : Attr) :
    let q := startElementCopy e
    q.name = e.name ∧ q.attrs = some (e.attrs.getD []) ∧
    (attrViews e q i a false).2.attrs = some (e.attrs.getD []) ∧
    (attrViews e q i a true).1.attrs = e.attrs := by
  simp [startElementCopy, attrViews, copyAttrs_allocated]

end GoLean.Encoding.Xml
