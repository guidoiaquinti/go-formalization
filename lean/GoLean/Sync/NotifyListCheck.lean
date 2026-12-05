namespace GoLean.Sync

/-- Go 1.27.0 sync/runtime.go:52 and runtime/sema.go:725–730. -/
def notifyListCheck (supplied runtimeSize : Nat) : Except Unit Unit :=
  if supplied == runtimeSize then .ok () else .error ()

theorem notifyListCheck_equal (size : Nat) :
    notifyListCheck size size = .ok () := by
  simp [notifyListCheck]

theorem notifyListCheck_mismatch (supplied runtimeSize : Nat) (h : supplied ≠ runtimeSize) :
    notifyListCheck supplied runtimeSize = .error () := by
  simp [notifyListCheck, h]

/-- Go 1.27.0 sync/runtime.go:53–56 and sync/runtime2.go.
With the default lock layout, two uint32 counters precede three pointer words. -/
def notifyListInit (pointerBytes runtimeSize : Nat) : Except Unit Unit :=
  notifyListCheck (8 + 3 * pointerBytes) runtimeSize

theorem notifyListInit_native (pointerBytes : Nat) :
    notifyListInit pointerBytes (8 + 3 * pointerBytes) = .ok () :=
  notifyListCheck_equal _

end GoLean.Sync
