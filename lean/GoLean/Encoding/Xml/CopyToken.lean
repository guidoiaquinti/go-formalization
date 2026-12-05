import GoLean.Encoding.Xml.TokenMethods

namespace GoLean.Encoding.Xml

/-- The five type-switch cases carry their exact value types. Other
    dynamic types and the nil interface are abstract pass-through values.
    An opaque value can include reference identity when Go preserves it. -/
inductive Token (Other : Type) where
  | charData (data : Data)
  | comment (data : Data)
  | directive (data : Data)
  | procInst (instruction : ProcInst)
  | startElement (element : StartElement)
  | other (value : Other)

/-- Go 1.27.0 src/encoding/xml/xml.go:112–127. Retain the dynamic
    value type on each delegated copy, or return the incoming interface. -/
def copyToken {Other : Type} : Token Other → Token Other
  | .charData data => .charData (charDataCopy data).copied
  | .comment data => .comment (commentCopy data).copied
  | .directive data => .directive (directiveCopy data).copied
  | .procInst instruction => .procInst (procInstCopy instruction)
  | .startElement element => .startElement (startElementCopy element)
  | .other value => .other value

theorem copyToken_bytes {Other : Type} (data : Data) :
    copyToken (Token.charData (Other := Other) data) = .charData data ∧
    copyToken (Token.comment (Other := Other) data) = .comment data ∧
    copyToken (Token.directive (Other := Other) data) = .directive data := by
  simp [copyToken, commentCopy, directiveCopy, charDataCopy, GoLean.Bytes.cloneBytes_contents]

theorem copyToken_instruction {Other : Type} (instruction : ProcInst) :
    copyToken (Token.procInst (Other := Other) instruction) = .procInst instruction := by
  cases instruction
  simp [copyToken, procInstCopy, charDataCopy, GoLean.Bytes.cloneBytes_contents]

theorem copyToken_start {Other : Type} (element : StartElement) (i : Nat) (replacement : Attr) :
    let result := { element with attrs := some (element.attrs.getD []) }
    copyToken (Token.startElement (Other := Other) element) = .startElement result ∧
    (attrViews element result i replacement false).2.attrs = result.attrs ∧
    (attrViews element result i replacement true).1.attrs = element.attrs := by
  obtain ⟨_, h, _, _⟩ := startElementCopy_spec element i replacement
  simp [copyToken, startElementCopy, attrViews] at *
  exact h

theorem copyToken_other {Other : Type} (value : Other) :
    copyToken (.other value) = .other value := rfl

/-- Project any copied token with bytes to the two independently
    writable views used by the delegated models. -/
def bytePayload {Other : Type} : Token Other → Data
  | .charData data | .comment data | .directive data => data
  | .procInst instruction => instruction.inst
  | _ => none

def byteTokenViews {Other : Type} (token : Token Other) : CopyState :=
  ⟨bytePayload token, bytePayload (copyToken token)⟩

theorem copyToken_byteWrites {Other : Type} (token : Token Other) (i j x y : Nat) :
    let views : CopyState := ⟨bytePayload token, bytePayload (copyToken token)⟩
    views.copied = bytePayload token ∧
    (writeOriginal views i x).copied = bytePayload token ∧
    (writeCopy views j y).original = bytePayload token := by
  cases token <;> simp [bytePayload, copyToken,
    writeOriginal, writeCopy, commentCopy, directiveCopy, procInstCopy,
    charDataCopy, GoLean.Bytes.cloneBytes_contents]

end GoLean.Encoding.Xml
