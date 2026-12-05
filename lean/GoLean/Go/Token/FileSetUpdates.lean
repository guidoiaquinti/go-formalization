import GoLean.Go.Token.NewFileSet

namespace GoLean.Go.Token

/-- Go 1.27.0 src/go/token/position.go:463–489. Identities
stand for successfully allocated file pointers. -/
def fileSetAddFile (state : FileSetView) (maxInt requested size : Int) (id : Nat) :
    Except String (Int × FileSetView) :=
  let base := if requested < 0 then state.base else requested
  let next := base + size + 1
  if base < state.base then .error "base"
  else if size < 0 then .error "size"
  else if maxInt < next then .error "overflow"
  else .ok (base, ⟨next, state.files ++ [id], some id⟩)

/-- Go 1.27.0 src/go/token/position.go:529–539. Unique file identities
encode the matching pointer after the tree key has been located. -/
def fileSetRemoveFile (state : FileSetView) (id : Nat) : FileSetView :=
  { state with
    files := state.files.filter (· != id)
    last := if state.last == some id then none else state.last }

theorem fileSetAddFile_wrongBase (state : FileSetView) (maxInt base size : Int) (id : Nat)
    (nonnegative : ¬ base < 0) (smaller : base < state.base) :
    fileSetAddFile state maxInt base size id = .error "base" := by
  simp [fileSetAddFile, nonnegative, smaller]

theorem fileSetRemoveFile_base (state : FileSetView) (id : Nat) :
    (fileSetRemoveFile state id).base = state.base := rfl

theorem fileSetRemoveFile_cached (state : FileSetView) (id : Nat)
    (cached : state.last = some id) :
    (fileSetRemoveFile state id).last = none := by simp [fileSetRemoveFile, cached]

end GoLean.Go.Token
