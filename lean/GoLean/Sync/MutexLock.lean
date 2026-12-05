namespace GoLean.Sync

inductive MutexLockOutcome where
  | acquired
  | blocked
  | nilReceiver

/-- Go 1.27.0 sync/mutex.go:42–47 and internal/sync/mutex.go:61–72.
A held mutex requires a slow path. This model stops before that path. -/
def mutexLock : Option Bool → MutexLockOutcome
  | none => .nilReceiver
  | some false => .acquired
  | some true => .blocked

theorem mutexLock_free : mutexLock (some false) = .acquired := rfl
theorem mutexLock_nil : mutexLock none = .nilReceiver := rfl

inductive MutexUnlockOutcome where
  | released
  | unlockedFatal
  | nilReceiver

/-- Go 1.27.0 sync/mutex.go:58–66 and internal/sync/mutex.go:187–205. -/
def mutexUnlock : Option Bool → MutexUnlockOutcome
  | none => .nilReceiver
  | some true => .released
  | some false => .unlockedFatal

theorem mutexUnlock_held : mutexUnlock (some true) = .released := rfl
theorem mutexUnlock_free : mutexUnlock (some false) = .unlockedFatal := rfl

end GoLean.Sync
