namespace GoLean.Runtime.AddressRange

structure OffAddr where
  word : UInt64

def add (address : OffAddr) (offset : UInt64) : OffAddr :=
  ⟨address.word + offset⟩

def sub (address : OffAddr) (offset : UInt64) : OffAddr :=
  ⟨address.word - offset⟩

def diff (a b : OffAddr) : UInt64 := a.word - b.word

def lessThan (arenaOffset : UInt64) (a b : OffAddr) : Bool :=
  a.word - arenaOffset < b.word - arenaOffset

def lessEqual (arenaOffset : UInt64) (a b : OffAddr) : Bool :=
  a.word - arenaOffset ≤ b.word - arenaOffset

def equal (a b : OffAddr) : Bool := a.word == b.word

def addr (a : OffAddr) : UInt64 := a.word

structure Range where
  base : OffAddr
  limit : OffAddr

def size (arenaOffset : UInt64) (a : Range) : UInt64 :=
  if lessThan arenaOffset a.base a.limit then diff a.limit a.base else 0

def contains (arenaOffset : UInt64) (a : Range) (address : UInt64) : Bool :=
  lessEqual arenaOffset a.base ⟨address⟩ && lessThan arenaOffset ⟨address⟩ a.limit

theorem add_wrap : addr (add ⟨0xffffffffffffffff⟩ 1) = 0 := rfl
theorem sub_wrap : addr (sub ⟨0⟩ 1) = 0xffffffffffffffff := rfl
theorem diff_wrap : diff ⟨0⟩ ⟨1⟩ = 0xffffffffffffffff := rfl
theorem lessThan_offset : lessThan 8 ⟨8⟩ ⟨7⟩ = true := by decide
theorem lessEqual_refl (arenaOffset : UInt64) (a : OffAddr) :
    lessEqual arenaOffset a a = true := by simp [lessEqual]
theorem equal_refl (a : OffAddr) : equal a a = true := by simp [equal]
theorem addr_roundtrip (word : UInt64) : addr ⟨word⟩ = word := rfl
theorem size_reversed (arenaOffset : UInt64) (r : Range)
    (h : lessThan arenaOffset r.base r.limit = false) : size arenaOffset r = 0 := by
  simp [size, h]
theorem contains_limit (arenaOffset : UInt64) (r : Range) :
    contains arenaOffset r r.limit.word = false := by
  simp [contains, lessThan]

end GoLean.Runtime.AddressRange
