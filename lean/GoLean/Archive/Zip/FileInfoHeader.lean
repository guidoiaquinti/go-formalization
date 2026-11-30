import GoLean.Archive.Zip.DOSTime
import GoLean.Archive.Zip.FileMode

namespace GoLean.Archive.Zip

structure InfoHeader where
  name : List Nat
  size64 : BitVec 64
  size32 : BitVec 32
  modified : HeaderTimes
  creator : BitVec 16
  attributes : BitVec 32

/-- Go 1.27.0 src/archive/zip/struct.go:208–223. The arguments project the
    four FileInfo callback results. Unspecified FileHeader fields start at zero. -/
def fileInfoHeader (name : List Nat) (size : BitVec 64) (seconds : Int)
    (nanos : Nat) (utc : CivilClock) (mode : BitVec 32) : InfoHeader :=
  let (creator, attrs) := fileHeaderSetMode 0 mode
  ⟨name, size, BitVec.ofNat 32 (min size.toNat 0xffffffff),
    fileHeaderSetModTime seconds nanos utc, creator, attrs⟩

theorem fileInfoHeader_size64 (name : List Nat) (size : BitVec 64) (seconds : Int)
    (nanos : Nat) (utc : CivilClock) (mode : BitVec 32) :
    (fileInfoHeader name size seconds nanos utc mode).size64 = size := rfl

end GoLean.Archive.Zip
