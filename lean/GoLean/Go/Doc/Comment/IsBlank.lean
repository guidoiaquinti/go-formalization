import Init.Data.BitVec.Basic

namespace GoLean.Go.Doc.Comment

/-- Go 1.27.0 src/go/doc/comment/parse.go, lines 543–546.
The Go string is represented by its bytes, including invalid UTF-8. -/
def isBlank (bytes : List (BitVec 8)) : Bool :=
  if bytes.length = 0 then true
  else if bytes.length = 1 then bytes.headD 0 == 10
  else false

theorem isBlank_spec (bytes : List (BitVec 8)) :
    isBlank bytes = true ↔ bytes = [] ∨ bytes = [10] := by
  cases bytes with
  | nil => simp [isBlank]
  | cons byte rest =>
    cases rest <;> simp [isBlank, List.length_cons]

end GoLean.Go.Doc.Comment
