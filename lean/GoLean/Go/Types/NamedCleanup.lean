import Init.Data.BitVec.Lemmas

namespace GoLean.Go.Types.NamedCleanup

structure State where
  attached : Bool
  instanceType : Bool
  underlying : Option Nat
  flags : BitVec 32
  loader : Bool

structure Outcome where
  state : State
  loadedWithChecker : Option Bool

/-- RHS is the already projected terminal type of a supported ordinary
    declaration or the type returned by its importer loader. -/
def cleanup (before : State) (rhs : Option Nat) : Outcome :=
  if before.instanceType then ⟨{ before with attached := false }, none⟩
  else if before.loader then
    ⟨{ before with attached := false, loader := false, underlying := rhs, flags := before.flags ||| 15 }, some before.attached⟩
  else
    let flags := if before.flags &&& 3 == 0 then before.flags ||| 7 else before.flags
    if rhs.isNone || flags.getLsbD 3 then
      ⟨{ before with attached := false, flags := flags }, none⟩
    else
      ⟨{ before with attached := false, underlying := rhs, flags := flags ||| 8 }, none⟩

theorem detach (before : State) (rhs : Option Nat) : (cleanup before rhs).state.attached = false := by
  simp only [cleanup]
  repeat' first | rfl | split

theorem preserve_instance (before : State) (rhs : Option Nat) (inst : before.instanceType = true) :
    cleanup before rhs = ⟨{ before with attached := false }, none⟩ := by
  simp [cleanup, inst]

theorem load_before_detach (before : State) (rhs : Option Nat)
    (ordinary : before.instanceType = false) (lazyLoad : before.loader = true) :
    cleanup before rhs =
      ⟨⟨false, false, rhs, before.flags ||| 15, false⟩, some before.attached⟩ := by
  simp [cleanup, ordinary, lazyLoad]

theorem fresh_resolves (linked : Bool) (rhs : Nat) :
    cleanup ⟨linked, false, none, 0, false⟩ (some rhs) =
      ⟨⟨false, false, some rhs, 15, false⟩, none⟩ := by simp [cleanup]

theorem cached_preserved (linked : Bool) (prior resolved : Nat) :
    cleanup ⟨linked, false, some prior, 15, false⟩ (some resolved) =
      ⟨⟨false, false, some prior, 15, false⟩, none⟩ := by simp [cleanup]

theorem nil_rhs (linked : Bool) :
    cleanup ⟨linked, false, none, 0, false⟩ none =
      ⟨⟨false, false, none, 7, false⟩, none⟩ := by simp [cleanup]

end GoLean.Go.Types.NamedCleanup
