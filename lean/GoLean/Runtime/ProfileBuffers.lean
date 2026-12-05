import GoLean.Runtime.ProfileDefault

namespace GoLean.Runtime.ProfileBuffers

/-- Go 1.27.0 runtime/mprof.go:1203–1227. The snapshot count is
provided separately from the destination size. -/
def threadCreateProfile (records size : Nat) : Nat × Bool × Nat :=
  ProfileDefault.goroutineProfile records size

/-- Go 1.27.0 runtime/mprof.go:1053–1063,1088–1111.
The model projects the copy gate before frame expansion. -/
def blockProfile (records size : Nat) : Nat × Bool × Nat :=
  ProfileDefault.goroutineProfile records size

theorem thread_short (records size : Nat) (h : size < records) :
    threadCreateProfile records size = (records, false, 0) :=
  ProfileDefault.goroutineProfile_short records size h

theorem block_exact (records : Nat) :
    blockProfile records records = (records, true, records) :=
  ProfileDefault.goroutineProfile_exact records

end GoLean.Runtime.ProfileBuffers
