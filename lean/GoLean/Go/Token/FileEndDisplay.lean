import GoLean.Go.Token.FileBase

namespace GoLean.Go.Token

/-- Go 1.27.0 src/go/token/position.go:135–138. -/
def fileEnd (file : Option FileView) : Option Int :=
  file.map fun f => f.base + f.size

/-- Go 1.27.0 src/go/token/position.go:114–118. -/
def fileString (file : Option FileView) : Option (List Nat) := do
  let name ← fileName file
  let base ← fileBase file
  let ending ← fileEnd file
  return name ++ (s!"({base}-{ending})").toList.map Char.toNat

/-- Go 1.27.0 src/go/token/position.go:235–248. The supplied offsets
are the physical line table. -/
def fileLineStart (base : Int) (lines : List Int) (line : Int) : Except String Int :=
  if line < 1 then .error "low"
  else match lines[line.toNat - 1]? with
    | none => .error "high"
    | some offset => .ok (base + offset)

theorem fileEnd_stored (file : FileView) :
    fileEnd (some file) = some (file.base + file.size) := rfl
theorem fileString_nil : fileString none = none := rfl
theorem fileLineStart_first (base offset : Int) (rest : List Int) :
    fileLineStart base (offset :: rest) 1 = .ok (base + offset) := rfl

theorem fileEnd_nil : fileEnd none = none := rfl

theorem fileLineStart_later :
    fileLineStart 11 [0, 4, 8] 3 = .ok 19 := rfl

theorem fileLineStart_invalid :
    fileLineStart 11 [0, 4, 8] 0 = .error "low" ∧
    fileLineStart 11 [0, 4, 8] 4 = .error "high" := ⟨rfl, rfl⟩

end GoLean.Go.Token
