import GoLean.Runtime.FindModuleData

namespace GoLean.Runtime.RawFunctionInfo

open GoLean.Runtime.FindModuleData (Module findModule findModule_first findModule_missing)

/-- The input table consists of the nonempty linked PC/line metadata ranges. -/
def funcInfo (address : Nat) (windows : List Module) : Nat × Option Nat :=
  (address, findModule address windows)

theorem funcInfo_missing (address : Nat) (windows : List Module)
    (miss : ∀ window ∈ windows, ¬ (window.low ≤ address ∧ address < window.high)) :
    funcInfo address windows = (address, none) := by
  simp [funcInfo, findModule_missing address windows miss]

theorem funcInfo_first (address : Nat) (before after : List Module) (window : Module)
    (miss : ∀ prior ∈ before, ¬ (prior.low ≤ address ∧ address < prior.high))
    (hit : window.low ≤ address ∧ address < window.high) :
    funcInfo address (before ++ window :: after) = (address, some window.identity) := by
  simp [funcInfo, findModule_first address before after window miss hit]

end GoLean.Runtime.RawFunctionInfo
