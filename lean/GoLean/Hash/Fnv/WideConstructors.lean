namespace GoLean.Hash.Fnv.WideConstructors

/-- Go 1.27.0 hash/fnv/fnv.go:58–61. The initial FNV-1 accumulator. -/
def new64 : BitVec 64 := 0xcbf29ce484222325

/-- Go 1.27.0 hash/fnv/fnv.go:65–68. The initial FNV-1a accumulator. -/
def new64a : BitVec 64 := 0xcbf29ce484222325

/-- Go 1.27.0 hash/fnv/fnv.go:72–77. The high and low words in array order. -/
def new128 : BitVec 64 × BitVec 64 :=
  (0x6c62272e07bb0142, 0x62b821756295c58d)

/-- Go 1.27.0 hash/fnv/fnv.go:81–86. The high and low words in array order. -/
def new128a : BitVec 64 × BitVec 64 :=
  (0x6c62272e07bb0142, 0x62b821756295c58d)

theorem new64_offset : new64.toNat = 14695981039346656037 := rfl
theorem new64a_offset : new64a.toNat = 14695981039346656037 := rfl
theorem new128_offset : new128.1.toNat * 2^64 + new128.2.toNat =
    144066263297769815596495629667062367629 := rfl
theorem new128a_offset : new128a.1.toNat * 2^64 + new128a.2.toNat =
    144066263297769815596495629667062367629 := rfl

end GoLean.Hash.Fnv.WideConstructors
