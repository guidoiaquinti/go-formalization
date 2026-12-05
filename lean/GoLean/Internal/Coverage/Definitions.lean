import Std.Tactic.BVDecide

namespace GoLean.Internal.Coverage

def counterModeString : Nat → String
  | 1 => "set"
  | 2 => "count"
  | 3 => "atomic"
  | 4 => "regonly"
  | 5 => "testmain"
  | _ => "<invalid>"

def parseCounterMode : String → Nat
  | "set" => 1
  | "count" => 2
  | "atomic" => 3
  | "regonly" => 4
  | "testmain" => 5
  | _ => 0

def counterGranularityString : Nat → String
  | 1 => "perblock"
  | 2 => "perfunc"
  | _ => "<invalid>"

def round4 (x : BitVec 64) : BitVec 64 := (x + 3) &&& ~~~3

private def runtimePackages : List String :=
  ["internal/asan",
   "internal/byteorder",
   "internal/coverage/rtcov",
   "internal/cpu",
   "internal/bytealg",
   "internal/goarch",
   "internal/abi",
   "internal/chacha8rand",
   "internal/godebugs",
   "internal/goexperiment",
   "internal/goos",
   "internal/msan",
   "internal/profilerecord",
   "internal/race",
   "internal/runtime/atomic",
   "internal/runtime/exithook",
   "internal/runtime/gc",
   "internal/runtime/math",
   "internal/runtime/sys",
   "internal/runtime/maps",
   "internal/runtime/syscall/linux",
   "internal/runtime/syscall/windows",
   "internal/runtime/cgroup",
   "internal/strconv",
   "internal/stringslite",
   "runtime"]

def hardCodedPkgID (path : String) : Int :=
  match runtimePackages.idxOf? path with
  | some i => -(i : Int) - 2
  | none => -1

theorem counterModeString_invalid (m : Nat) (invalid : 5 < m) :
    counterModeString m = "<invalid>" := by
  simp [counterModeString]; split <;> first | omega | rfl

theorem parseCounterMode_roundTrip :
    [1, 2, 3, 4, 5].map (parseCounterMode ∘ counterModeString) = [1, 2, 3, 4, 5] := rfl

theorem counterGranularityString_invalid (m : Nat) (invalid : 2 < m) :
    counterGranularityString m = "<invalid>" := by
  simp [counterGranularityString]; split <;> first | omega | rfl

theorem round4_aligned (x : BitVec 64) : round4 x &&& 3 = 0 := by
  unfold round4
  bv_decide

theorem hardCodedPkgID_range (path : String) :
    hardCodedPkgID path = -1 ∨ hardCodedPkgID path ≤ -2 := by
  unfold hardCodedPkgID
  split
  · rename_i i _
    right
    have nonnegative : 0 ≤ (i : Int) := Int.natCast_nonneg i
    omega
  · exact Or.inl rfl

end GoLean.Internal.Coverage
