import GoLean.Go.Doc.ReaderHelpers

namespace GoLean.Go.Doc

private def toNameBytes (name : String) : List Nat :=
  name.toUTF8.data.toList.map UInt8.toNat

def predeclaredFunctionBytes : List (List Nat) :=
  ["append", "cap", "clear", "close", "complex", "copy", "delete", "imag", "len",
    "make", "max", "min", "new", "panic", "print", "println", "real", "recover"].map toNameBytes

def predeclaredConstantBytes : List (List Nat) :=
  ["false", "iota", "nil", "true"].map toNameBytes

/-- Go 1.27.0, src/go/doc/reader.go:928–984. Each map is represented by
its true-valued keys, so a missing key produces false. The type keys are
shared with the reader's separate, type-only lookup. -/
def isPredeclared (name : List Nat) : Bool :=
  predeclaredNameBytes.contains name ||
    predeclaredFunctionBytes.contains name || predeclaredConstantBytes.contains name

theorem isPredeclared_spec (name : List Nat) :
    isPredeclared name = true ↔
      name ∈ predeclaredNameBytes ++ predeclaredFunctionBytes ++ predeclaredConstantBytes := by
  simp [isPredeclared, or_assoc]

end GoLean.Go.Doc
