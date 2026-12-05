namespace GoLean.Archive.Tar

structure StatTimestamp where
  seconds : Int
  nanoseconds : Nat

structure StatTimes where
  access : StatTimestamp
  modification : StatTimestamp
  change : StatTimestamp

/-- Go 1.27.0 archive/tar/stat_actime1.go and stat_actime2.go:14–16.
For canonical timespecs, the observable Unix instant keeps both fields. -/
def statAtime (metadata : StatTimes) : Int × Nat :=
  (metadata.access.seconds, metadata.access.nanoseconds)

theorem statAtime_access (access modification change : StatTimestamp) :
    statAtime ⟨access, modification, change⟩ = (access.seconds, access.nanoseconds) := rfl

end GoLean.Archive.Tar
