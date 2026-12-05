import GoLean.Cmp.Compare
import GoLean.Internal.Coverage.CounterMerge

namespace GoLean.Internal.Coverage.Cformat

structure FunctionKey where
  file : Nat
  name : Nat
  literal : Bool
  deriving BEq

structure UnitKey where
  functionID : Nat
  startLine : Nat
  endLine : Nat
  startColumn : Nat
  endColumn : Nat
  statements : Nat
  parent : Nat
  deriving BEq

structure Package where
  functions : List FunctionKey := []
  counters : List (UnitKey × BitVec 32) := []

structure Formatter where
  mode : Nat
  current : Nat
  packages : List (Nat × Package)

def newFormatter (mode : Nat) : Formatter := ⟨mode, 0, []⟩

private def findPackage (state : Formatter) (name : Nat) : Option Package :=
  (state.packages.find? fun entry => entry.1 == name).map Prod.snd

def setPackage (state : Formatter) (name : Nat) : Formatter :=
  if name = state.current then state
  else
    let packages := if (findPackage state name).isSome then state.packages
      else (name, {}) :: state.packages
    { state with current := name, packages := packages }

/-- None represents the panic when AddUnit has no active package. -/
def addUnit (state : Formatter) (function : FunctionKey) (unit : UnitKey)
    (count : BitVec 32) : Option Formatter := do
  let package ← findPackage state state.current
  let known := package.functions.idxOf? function
  let functions := if known.isSome then package.functions else package.functions ++ [function]
  let key := { unit with functionID := known.getD package.functions.length }
  let previous := ((package.counters.find? fun entry => entry.1 == key).map Prod.snd).getD 0
  let merged :=
    if state.mode = 1 then (if previous != 0 || count != 0 then 1 else 0)
    else (CounterMerge.saturatingAdd previous count).1
  let counters := (key, merged) :: package.counters.filter (fun entry => entry.1 != key)
  return { state with packages := state.packages.map fun (name, old) =>
    (name, if name = state.current then ⟨functions, counters⟩ else old) }

private def coordinates (functions : List FunctionKey) (unit : UnitKey) : List Int :=
  let file := (functions[unit.functionID]?).map FunctionKey.file |>.getD 0
  [file, unit.startLine, unit.endLine, unit.startColumn, unit.endColumn, unit.statements]

def sortUnits (functions : List FunctionKey) (units : List (UnitKey × α)) :
    List (UnitKey × α) :=
  units.mergeSort fun (u, _) (v, _) =>
    decide (Cmp.compareBytes (coordinates functions u) (coordinates functions v) ≤ 0)

theorem newFormatter_empty (mode : Nat) : (newFormatter mode).packages = [] := rfl

theorem setPackage_same (state : Formatter) :
    setPackage state state.current = state := by simp [setPackage]

theorem addUnit_inactive (mode : Nat) (function : FunctionKey) (unit : UnitKey) (count : BitVec 32) :
    addUnit (newFormatter mode) function unit count = none := rfl

theorem sortUnits_length (functions : List FunctionKey) (units : List (UnitKey × α)) :
    (sortUnits functions units).length = units.length := by simp [sortUnits]

end GoLean.Internal.Coverage.Cformat
