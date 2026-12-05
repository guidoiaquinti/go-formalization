import GoLean.Strings.ByteSearch

namespace GoLean.Go.Doc

/-- Go 1.27.0, src/go/doc/reader.go:886. Remove one leading star byte. -/
def removeStar (name : List UInt8) : List UInt8 :=
  if name.head? = some 42 then name.drop 1 else name

theorem removeStar_spec (name : List UInt8) :
    removeStar name = (match name with | 42 :: rest => rest | _ => name) := by
  cases name with
  | nil => rfl
  | cons byte rest =>
    by_cases star : byte = 42
    · subst byte
      rfl
    · simp [removeStar, star]

/-- Go 1.27.0, src/go/doc/example.go:691–702. The two slices are
independent, including when a closing bracket precedes the opening one. -/
def nameWithoutInst (name : List UInt8) : List UInt8 :=
  match GoLean.Strings.indexByte name 91 with
  | none => name
  | some start =>
    match GoLean.Strings.lastIndexByte name 93 with
    | none => name
    | some stop => name.take start ++ name.drop (stop + 1)

theorem nameWithoutInst_missing (name : List UInt8) (missing : 91 ∉ name ∨ 93 ∉ name) :
    nameWithoutInst name = name := by
  rcases missing with noOpen | noClose
  · simp [nameWithoutInst, (GoLean.Strings.indexByte_missing name 91).mpr noOpen]
  · unfold nameWithoutInst
    split <;> simp [(GoLean.Strings.lastIndexByte_missing name 93).mpr noClose]

theorem nameWithoutInst_edges (name : List UInt8) (start stop : Nat)
    (openBound : start < name.length) (closeBound : stop < name.length)
    (opening : name[start] = 91) (closing : name[stop] = 93)
    (first : ∀ i (h : i < start), 91 ≠ name[i]'(Nat.lt_trans h openBound))
    (last : ∀ i (h : i < name.length), stop < i → 93 ≠ name[i]) :
    nameWithoutInst name = name.take start ++ name.drop (stop + 1) := by
  rw [nameWithoutInst,
    (GoLean.Strings.indexByte_found name 91 start).mpr ⟨openBound, opening.symm, first⟩,
    (GoLean.Strings.lastIndexByte_found name 93 stop).mpr ⟨closeBound, closing.symm, last⟩]

end GoLean.Go.Doc
