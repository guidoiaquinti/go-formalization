import GoLean.Archive.Tar.StatCtime

namespace GoLean.Archive.Tar

inductive UnixDeviceLayout where
  | linux
  | darwin
  | other

structure UnixStatMetadata where
  uid : Nat
  gid : Nat
  times : StatTimes
  device : BitVec 64

structure UnixHeader (α : Type) where
  uid : Nat
  gid : Nat
  access : Int × Nat
  change : Int × Nat
  major : Int
  minor : Int
  other : α

private def linuxDevice (dev : BitVec 64) : BitVec 32 × BitVec 32 :=
  (((dev &&& 0x00000000000fff00) >>> 8 ||| (dev &&& 0xfffff00000000000) >>> 32).setWidth 32,
   ((dev &&& 0x00000000000000ff) ||| (dev &&& 0x00000ffffff00000) >>> 12).setWidth 32)

private def darwinDevice (dev : BitVec 64) : BitVec 32 × BitVec 32 :=
  (((dev >>> 24) &&& 0xff).setWidth 32, (dev &&& 0xffffff).setWidth 32)

private theorem linuxDevice_bits (dev : BitVec 64) :
    linuxDevice dev =
      (dev.extractLsb' 44 20 ++ dev.extractLsb' 8 12, dev.extractLsb' 20 24 ++ dev.extractLsb' 0 8) := by
  apply Prod.ext
  · have lowMask : ∀ i : Fin 32, (0x00000000000fff00 : BitVec 64).getLsbD (8 + i.val) =
        decide (i.val < 12) := by decide
    have highMask : ∀ i : Fin 32, (0xfffff00000000000 : BitVec 64).getLsbD (32 + i.val) =
        decide (12 ≤ i.val) := by decide
    apply BitVec.eq_of_getLsbD_eq_iff.mpr
    intro i hi
    simp only [linuxDevice, BitVec.getLsbD_setWidth, BitVec.getLsbD_and, BitVec.getLsbD_or,
      BitVec.getLsbD_ushiftRight, BitVec.getLsbD_append, BitVec.getLsbD_extractLsb']
    rw [lowMask ⟨i, hi⟩, highMask ⟨i, hi⟩]
    by_cases low : i < 12
    · simp [hi, low, show ¬ 12 ≤ i by omega]
    · simp [hi, low, show 12 ≤ i by omega, show i - 12 < 20 by omega,
        show 44 + (i - 12) = 32 + i by omega]
  · have lowMask : ∀ i : Fin 32, (0x00000000000000ff : BitVec 64).getLsbD i.val =
        decide (i.val < 8) := by decide
    have highMask : ∀ i : Fin 32, (0x00000ffffff00000 : BitVec 64).getLsbD (12 + i.val) =
        decide (8 ≤ i.val) := by decide
    apply BitVec.eq_of_getLsbD_eq_iff.mpr
    intro i hi
    simp only [linuxDevice, BitVec.getLsbD_setWidth, BitVec.getLsbD_and, BitVec.getLsbD_or,
      BitVec.getLsbD_ushiftRight, BitVec.getLsbD_append, BitVec.getLsbD_extractLsb']
    erw [lowMask ⟨i, hi⟩, highMask ⟨i, hi⟩]
    by_cases low : i < 8
    · simp [hi, low, show ¬ 8 ≤ i by omega]
    · simp [hi, low, show 8 ≤ i by omega, show i - 8 < 24 by omega,
        show 20 + (i - 8) = 12 + i by omega]

private theorem darwinDevice_bits (dev : BitVec 64) :
    darwinDevice dev = ((dev.extractLsb' 24 8).zeroExtend 32, (dev.extractLsb' 0 24).zeroExtend 32) := by
  apply Prod.ext
  · have mask : ∀ i : Fin 32, (0xff : BitVec 64).getLsbD i.val = decide (i.val < 8) := by decide
    apply BitVec.eq_of_getLsbD_eq_iff.mpr
    intro i hi
    simp only [darwinDevice, BitVec.zeroExtend, BitVec.getLsbD_setWidth, BitVec.getLsbD_and,
      BitVec.getLsbD_ushiftRight, BitVec.getLsbD_extractLsb']
    rw [mask ⟨i, hi⟩, Bool.and_comm (dev.getLsbD (24 + i))]
  · have mask : ∀ i : Fin 32, (0xffffff : BitVec 64).getLsbD i.val = decide (i.val < 24) := by decide
    apply BitVec.eq_of_getLsbD_eq_iff.mpr
    intro i hi
    simp only [darwinDevice, BitVec.zeroExtend, BitVec.getLsbD_setWidth, BitVec.getLsbD_and,
      BitVec.getLsbD_extractLsb', Nat.zero_add]
    rw [mask ⟨i, hi⟩, Bool.and_comm (dev.getLsbD i)]

/-- Go 1.27.0 archive/tar/stat_unix.go:26 onward, with name lookups disabled.
Device layouts here represent Linux and Darwin only. -/
def statUnix (metadata : Option UnixStatMetadata) (layout : UnixDeviceLayout)
    (flag : Nat) (header : UnixHeader α) : Except Unit (UnixHeader α) :=
  match metadata with
  | none => .ok header
  | some stat =>
    let device := if flag = 51 ∨ flag = 52 then
      match layout with
      | .linux =>
        let pair := linuxDevice stat.device
        (Int.ofNat pair.1.toNat, Int.ofNat pair.2.toNat)
      | .darwin =>
        let pair := darwinDevice stat.device
        (Int.ofNat pair.1.toNat, Int.ofNat pair.2.toNat)
      | .other => (header.major, header.minor)
    else (header.major, header.minor)
    .ok { header with
      uid := stat.uid, gid := stat.gid
      access := statAtime stat.times, change := statCtime stat.times
      major := device.1, minor := device.2 }

theorem statUnix_otherSys (layout : UnixDeviceLayout) (flag : Nat) (header : UnixHeader α) :
    statUnix none layout flag header = .ok header := rfl

theorem statUnix_fields (stat : UnixStatMetadata) (layout : UnixDeviceLayout) (flag : Nat)
    (header : UnixHeader α) (nonDevice : ¬ (flag = 51 ∨ flag = 52)) :
    statUnix (some stat) layout flag header = .ok
      ⟨stat.uid, stat.gid, (stat.times.access.seconds, stat.times.access.nanoseconds),
        (stat.times.change.seconds, stat.times.change.nanoseconds), header.major, header.minor, header.other⟩ := by
  simp [statUnix, nonDevice, statAtime, statCtime]

theorem statUnix_linuxDevice (stat : UnixStatMetadata) (flag : Nat) (header : UnixHeader α)
    (device : flag = 51 ∨ flag = 52) :
    statUnix (some stat) .linux flag header = .ok
      ⟨stat.uid, stat.gid, (stat.times.access.seconds, stat.times.access.nanoseconds),
        (stat.times.change.seconds, stat.times.change.nanoseconds),
        Int.ofNat (stat.device.extractLsb' 44 20 ++ stat.device.extractLsb' 8 12).toNat,
        Int.ofNat (stat.device.extractLsb' 20 24 ++ stat.device.extractLsb' 0 8).toNat, header.other⟩ := by
  simp [statUnix, device, statAtime, statCtime, linuxDevice_bits]

theorem statUnix_darwinDevice (stat : UnixStatMetadata) (flag : Nat) (header : UnixHeader α)
    (device : flag = 51 ∨ flag = 52) :
    statUnix (some stat) .darwin flag header = .ok
      ⟨stat.uid, stat.gid, (stat.times.access.seconds, stat.times.access.nanoseconds),
        (stat.times.change.seconds, stat.times.change.nanoseconds),
        Int.ofNat ((stat.device.extractLsb' 24 8).zeroExtend 32).toNat,
        Int.ofNat ((stat.device.extractLsb' 0 24).zeroExtend 32).toNat, header.other⟩ := by
  simp [statUnix, device, statAtime, statCtime, darwinDevice_bits]

end GoLean.Archive.Tar
