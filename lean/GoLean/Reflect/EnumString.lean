namespace GoLean.Reflect

private def kindNames : Array String :=
  #["invalid", "bool", "int", "int8", "int16", "int32", "int64", "uint",
    "uint8", "uint16", "uint32", "uint64", "uintptr", "float32", "float64",
    "complex64", "complex128", "array", "chan", "func", "interface", "map", "ptr",
    "slice", "string", "struct", "unsafe.Pointer"]

/-- Go 1.27.0 src/reflect/type.go:492–527. Test the unsigned machine word
against the table length, then interpret it as signed for decimal fallback. -/
def kindString {width : Nat} (k : BitVec width) : String :=
  if within : k.toNat < kindNames.size then kindNames[k.toNat] else "kind" ++ toString k.toInt

/-- Go 1.27.0 src/reflect/type.go:1015–1025. Use special spellings for
the three direction values and signed decimal for all other values. -/
def chanDirString {width : Nat} (d : BitVec width) : String :=
  match d.toInt with
  | 1 => "<-chan"
  | 2 => "chan<-"
  | 3 => "chan"
  | n => "ChanDir" ++ toString n

theorem kindString_wordMax :
    kindString (BitVec.ofNat 32 0xffffffff) = "kind-1" ∧
    kindString (BitVec.ofNat 64 0xffffffffffffffff) = "kind-1" := ⟨rfl, rfl⟩

theorem chanDirString_both {width : Nat} (d : BitVec width) (h : d.toInt = 3) :
    chanDirString d = "chan" := by simp [chanDirString, h]

end GoLean.Reflect
