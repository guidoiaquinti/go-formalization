import GoLean.Archive.Tar.StatAtime

namespace GoLean.Archive.Tar

/-- Go 1.27.0 archive/tar/stat_actime1.go and stat_actime2.go:18–20.
For canonical timespecs, the observable Unix instant keeps both change fields. -/
def statCtime (metadata : StatTimes) : Int × Nat :=
  (metadata.change.seconds, metadata.change.nanoseconds)

theorem statCtime_change (access modification change : StatTimestamp) :
    statCtime ⟨access, modification, change⟩ = (change.seconds, change.nanoseconds) := rfl

end GoLean.Archive.Tar
