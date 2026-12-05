namespace GoLean.Sync

/-- An interface containing a read-lock adapter, possibly with a nil pointer. -/
inductive ReadLocker (α : Type) where
  | adapter (mutex : Option α)

/-- Go 1.27.0 sync/rwmutex.go:240–244. The pointer conversion preserves identity. -/
def rwMutexRLocker (mutex : Option α) : ReadLocker α :=
  .adapter mutex

theorem rwMutexRLocker_identity (mutex : Option α) :
    rwMutexRLocker mutex = .adapter mutex := rfl

/-- Go 1.27.0 sync/rwmutex.go:246. In an uncontended call the
converted receiver acquires one additional read hold. -/
def rlockerLock : ReadLocker Nat → Except Unit Nat
  | .adapter none => .error ()
  | .adapter (some readers) => .ok (readers + 1)

theorem rlockerLock_acquires (readers : Nat) :
    rlockerLock (.adapter (some readers)) = .ok (readers + 1) := rfl

theorem rlockerLock_nil : rlockerLock (.adapter none) = .error () := rfl

/-- Go 1.27.0 sync/rwmutex.go:247. A valid read release removes one hold.
A missing receiver panics, and a live receiver with no holds is invalid. -/
inductive ReadUnlockFault where
  | nilReceiver
  | noReadHold

def rlockerUnlock : ReadLocker Nat → Except ReadUnlockFault Nat
  | .adapter none => .error .nilReceiver
  | .adapter (some 0) => .error .noReadHold
  | .adapter (some (readers + 1)) => .ok readers

theorem rlockerUnlock_releases (readers : Nat) :
    rlockerUnlock (.adapter (some (readers + 1))) = .ok readers := rfl

theorem rlockerUnlock_nil :
    rlockerUnlock (.adapter none) = .error .nilReceiver := rfl

end GoLean.Sync
