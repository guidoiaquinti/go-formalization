import GoLean.Regexp.Syntax.EmptyWidth

namespace GoLean.Regexp

/-- Go 1.27.0 src/regexp/exec.go:128–169. Every requested flag must
be supplied by the two neighboring signed rune values. -/
def lazyFlagMatch (before after : Int) (op : BitVec 8) : Bool :=
  (op &&& GoLean.Regexp.Syntax.emptyOpContext before after) == op

theorem lazyFlagMatch_zero (before after : Int) : lazyFlagMatch before after 0 = true := by
  simp [lazyFlagMatch]

structure MachineCaptures where
  capacity : Option Nat
  length : Nat

structure MachineThread where
  identity : Nat
  captures : MachineCaptures

structure MachinePool where
  captures : MachineCaptures
  pool : List MachineThread
  dense : List (Option Nat)

private def resize (s : MachineCaptures) (n : Int) : Option MachineCaptures :=
  if n < 0 || s.capacity.getD 0 < n.toNat then none
  else some {s with length := n.toNat}

private def resizeThreads (pool : List MachineThread) (n : Int) :
    Bool × List MachineThread :=
  match pool with
  | [] => (true, [])
  | t :: ts =>
    match resize t.captures n with
    | none => (false, pool)
    | some captures =>
      let (ok, rest) := resizeThreads ts n
      (ok, {t with captures := captures} :: rest)

/-- Go 1.27.0 src/regexp/exec.go:95–100. Reslice pool captures first,
preserving earlier changes if a later reslice panics. -/
def machineInit (m : MachinePool) (n : Int) : Bool × MachinePool :=
  let (ok, pool) := resizeThreads m.pool n
  let next := {m with pool := pool}
  if !ok then (false, next)
  else
    match resize m.captures n with
    | none => (false, next)
    | some captures => (true, {next with captures := captures})

theorem machineInit_negative_empty (m : MachinePool) (n : Int) (empty : m.pool = [])
    (negative : n < 0) : machineInit m n = (false, m) := by
  cases m
  simp_all [machineInit, resizeThreads, resize]

/-- Go 1.27.0 src/regexp/exec.go:104–115. Pop the last pooled thread, or
make a zero-initialized capture slice shaped like the machine's slice.
The returned thread receives the supplied instruction in either case. -/
def machineAlloc (m : MachinePool) (instruction : Nat) :
    MachineThread × Nat × MachinePool :=
  match m.pool.getLast? with
  | some thread => (thread, instruction, {m with pool := m.pool.dropLast})
  | none => (⟨0, ⟨some (m.captures.capacity.getD 0), m.captures.length⟩⟩, instruction, m)

theorem machineAlloc_empty (m : MachinePool) (instruction : Nat) (empty : m.pool = []) :
    (machineAlloc m instruction).1.identity = 0 := by simp [machineAlloc, empty]

/-- Go 1.27.0 src/regexp/exec.go:246–253. Return nonnil dense
threads to the pool in queue order and clear the dense length. -/
def machineClear (pool : List Nat) (dense : List (Option Nat)) : List Nat × List (Option Nat) :=
  (pool ++ dense.filterMap id, [])

theorem machineClear_empty (pool : List Nat) : machineClear pool [] = (pool, []) := by
  simp [machineClear]

end GoLean.Regexp
