import GoLean.Runtime.ProfileDefault

namespace GoLean.Runtime.ProfileRates

/-- Go 1.27.0 runtime/mprof.go:483–498. The fixtures use small
positive products exactly representable in float64. -/
def setBlockProfileRate (rate : Int) (ticksPerSecond : Nat) : Nat :=
  if rate ≤ 0 then 0 else
    if rate == 1 then 1 else max 1 (rate.toNat * ticksPerSecond / 1000000000)

def setMutexProfileFraction (previous : Nat) (rate : Int) : Nat × Nat :=
  (previous, if rate < 0 then previous else rate.toNat)

def mutexProfile (records size : Nat) : Nat × Bool × Nat :=
  ProfileDefault.goroutineProfile records size

def cpuProfile : Except String (List Nat) := .error "CPUProfile no longer available"

theorem block_disabled (rate : Int) (ticks : Nat) (h : rate ≤ 0) :
    setBlockProfileRate rate ticks = 0 := by simp [setBlockProfileRate, h]
theorem mutex_fraction_query (old : Nat) (rate : Int) (h : rate < 0) :
    setMutexProfileFraction old rate = (old, old) := by simp [setMutexProfileFraction, h]
theorem mutex_profile_short (records size : Nat) (h : size < records) :
    mutexProfile records size = (records, false, 0) :=
  ProfileDefault.goroutineProfile_short records size h
theorem cpu_profile_panics : cpuProfile = .error "CPUProfile no longer available" := rfl

end GoLean.Runtime.ProfileRates
