namespace GoLean.Sync

/-- Go 1.27.0 src/sync/rwmutex.go:144–165, after acquiring the writer mutex
and with race instrumentation disabled. For valid reader counts the signed
int32 operations do not overflow. The flag records a writer semaphore acquire. -/
def rwMutexLock (readerCount : Option Int) (readerWait : Int) :
    Option (Int × Int × Bool) :=
  readerCount.map fun count =>
    let pending := count - 1073741824
    let active := pending + 1073741824
    if active = 0 then (pending, readerWait, false)
    else
      let remaining := readerWait + active
      (pending, remaining, decide (remaining ≠ 0))

theorem rwMutexLock_nil (readerWait : Int) : rwMutexLock none readerWait = none := rfl

theorem rwMutexLock_noReaders (readerWait : Int) :
    rwMutexLock (some 0) readerWait = some (-1073741824, readerWait, false) := by
  simp [rwMutexLock]

theorem rwMutexLock_readers (active early : Nat) (nonzero : 0 < active) :
    rwMutexLock (some (active : Int)) (-(early : Int)) =
      some ((active : Int) - 1073741824, (active : Int) - (early : Int),
        decide (active ≠ early)) := by
  have positive : active ≠ 0 := by omega
  have remaining : -(early : Int) + (active : Int) = (active : Int) - (early : Int) := by omega
  have wait : ((active : Int) - (early : Int) = 0) = (active = early) := by
    apply propext
    omega
  simp [rwMutexLock, positive, remaining, wait]

end GoLean.Sync
