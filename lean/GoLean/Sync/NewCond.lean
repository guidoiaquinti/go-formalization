namespace GoLean.Sync

structure CondValue (α : Type) where
  locker : α

/-- Go 1.27.0 sync/cond.go:47–50. The locker is stored without invoking it. -/
def newCond (locker : α) : CondValue α :=
  ⟨locker⟩

theorem newCond_locker (locker : α) : (newCond locker).locker = locker := rfl

end GoLean.Sync
