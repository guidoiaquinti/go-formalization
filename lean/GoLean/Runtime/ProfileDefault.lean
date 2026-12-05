namespace GoLean.Runtime.ProfileDefault

/-- Immediate default assignment with a settled platform CPU count.
Go 1.27.0 runtime/debug.go:108–145. -/
def setDefaultGOMAXPROCS (_current _startup defaultCount : Nat) : Nat := defaultCount

/-- Destination size gate for an already collected profile.
Go 1.27.0 runtime/mprof.go:1641–1657. Only whole records are copied. -/
def goroutineProfile (records size : Nat) : Nat × Bool × Nat :=
  if records ≤ size then (records, true, records) else (records, false, 0)

theorem setDefault_uses_platform (current startup nativeDefault : Nat) :
    setDefaultGOMAXPROCS current startup nativeDefault = nativeDefault := rfl

theorem goroutineProfile_short (records size : Nat) (h : size < records) :
    goroutineProfile records size = (records, false, 0) := by
  simp [goroutineProfile, show ¬ records ≤ size from Nat.not_le.mpr h]

theorem goroutineProfile_exact (records : Nat) :
    goroutineProfile records records = (records, true, records) := by simp [goroutineProfile]

end GoLean.Runtime.ProfileDefault
