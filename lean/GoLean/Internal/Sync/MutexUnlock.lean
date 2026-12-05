import Init.Data.BitVec.Basic

namespace GoLean.Internal.Sync

inductive MutexUnlockResult where
  | panicNil
  | fatalUnlocked (subtracted : BitVec 32)
  | released (state : BitVec 32) (permits : Nat) (handoff : Bool)

/-- Go 1.27.0 src/internal/sync/mutex.go:202–235. The argument and the
current state agree until the non-starving CAS, which succeeds. -/
def mutexUnlockSlow (next : BitVec 32) : MutexUnlockResult :=
  if (next + 1) &&& 1 = 0 then .fatalUnlocked next
  else if next &&& 4 ≠ 0 then .released next 1 true
  else if next >>> 3 = 0 ∨ next &&& 7 ≠ 0 then .released next 0 false
  else .released ((next - 8) ||| 2) 1 false

/-- Go 1.27.0 src/internal/sync/mutex.go:187–200. The stable slow
decision assumes the non-starving CAS succeeds. -/
def mutexUnlock (state : Option (BitVec 32)) : MutexUnlockResult :=
  match state with
  | none => .panicNil
  | some old =>
    let next := old - 1
    if next = 0 then .released next 0 false
    else mutexUnlockSlow next

theorem mutexUnlock_empty : mutexUnlock (some 0) = .fatalUnlocked 0xffffffff := rfl
theorem mutexUnlock_fast : mutexUnlock (some 1) = .released 0 0 false := rfl
theorem mutexUnlock_wake : mutexUnlock (some 9) = .released 2 1 false := rfl
theorem mutexUnlock_handoff : mutexUnlock (some 13) = .released 12 1 true := rfl

theorem mutexUnlockSlow_unlocked : mutexUnlockSlow 1 = .fatalUnlocked 1 := rfl
theorem mutexUnlockSlow_woken : mutexUnlockSlow 10 = .released 10 0 false := rfl
theorem mutexUnlockSlow_wake : mutexUnlockSlow 8 = .released 2 1 false := rfl
theorem mutexUnlockSlow_handoff : mutexUnlockSlow 12 = .released 12 1 true := rfl

end GoLean.Internal.Sync
