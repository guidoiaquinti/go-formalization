import GoLean.Regexp.Inputs

namespace GoLean.Regexp

structure CacheSlice where
  length : Nat
  capacity : Nat

structure CacheQueue where
  sparse : Nat
  dense : CacheSlice

structure CacheMachine where
  regexp : Bool
  prog : Bool
  captures : CacheSlice
  threadCaps : List CacheSlice
  first : CacheQueue
  second : CacheQueue
  inputs : Inputs.State

private def emptySlice : CacheSlice := ⟨0, 0⟩
private def emptyQueue : CacheQueue := ⟨0, emptySlice⟩
private def emptyMachine : CacheMachine :=
  ⟨false, false, emptySlice, [], emptyQueue, emptyQueue, ⟨-1, 0, 0, 0, false⟩⟩

private def queueSize (slot instructions : Nat) : Nat :=
  [128, 512, 2048, 16384][slot]?.getD instructions

/-- Go 1.27.0 src/regexp/regexp.go:231–256. Model the chosen pool
entry, growing captures and both queues only when the source guards fire. -/
def regexpGet (pooled : Option CacheMachine) (slot instructions captures : Nat) :
    Bool × CacheMachine :=
  let m := pooled.getD emptyMachine
  let m := {m with regexp := true, prog := true}
  let m := if m.captures.capacity < captures then
    {m with captures := ⟨captures, captures⟩, threadCaps := m.threadCaps.map (fun _ => ⟨captures, captures⟩)}
    else m
  let size := queueSize slot instructions
  let m := if m.first.sparse < size then
    let fresh := CacheQueue.mk size ⟨0, size⟩
    {m with first := fresh, second := fresh}
    else m
  (pooled.isSome, m)

theorem regexpGet_reuse (m : CacheMachine) (slot instructions captures : Nat) :
    (regexpGet (some m) slot instructions captures).1 = true := rfl

/-- Go 1.27.0 src/regexp/regexp.go:259–264. Clear the machine references
and the selected input field, then deposit it in the chosen pool. -/
def regexpPut (m : CacheMachine) (slot : Nat) : Nat × CacheMachine :=
  (slot, {m with regexp := false, prog := false, inputs := Inputs.clear m.inputs})

theorem regexpPut_clears (m : CacheMachine) (slot : Nat) :
    (regexpPut m slot).2.regexp = false ∧ (regexpPut m slot).2.prog = false :=
  ⟨rfl, rfl⟩

end GoLean.Regexp
