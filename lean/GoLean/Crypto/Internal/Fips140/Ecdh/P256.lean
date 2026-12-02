namespace GoLean.Crypto.Internal.Fips140.Ecdh

inductive PointConstructor where
  | p224
  | p256
  | p384
  | p521
  deriving DecidableEq

structure NistCurve where
  allocation : Nat
  name : String
  constructor : PointConstructor
  orderStorage : Nat
  order : List (BitVec 8)

def p256Order : List (BitVec 8) :=
  [0xff, 0xff, 0xff, 0xff, 0x00, 0x00, 0x00, 0x00,
   0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
   0xbc, 0xe6, 0xfa, 0xad, 0xa7, 0x17, 0x9e, 0x84,
   0xf3, 0xb9, 0xca, 0xc2, 0xfc, 0x63, 0x25, 0x51]

/-- Go 1.27.0 crypto/internal/fips140/ecdh/ecdh.go:51,87–100.
The allocation counter identifies each new curve. The order slice refers
to the existing package storage, whose current bytes are supplied by the caller. -/
def p256 (next orderStorage : Nat) (order : List (BitVec 8)) : NistCurve × Nat :=
  (⟨next, "P-256", .p256, orderStorage, order⟩, next + 1)

theorem p256_nextAllocation (next storage : Nat) (order : List (BitVec 8)) :
    (p256 (p256 next storage order).2 storage order).1.allocation ≠
      (p256 next storage order).1.allocation := by
  simp [p256]

theorem p256_orderShared (next storage : Nat) (order : List (BitVec 8)) :
    (p256 next storage order).1.orderStorage = storage ∧
      (p256 next storage order).1.order = order := ⟨rfl, rfl⟩

def p384Order : List (BitVec 8) :=
  List.replicate 24 0xff ++
    [0xc7, 0x63, 0x4d, 0x81, 0xf4, 0x37, 0x2d, 0xdf,
     0x58, 0x1a, 0x0d, 0xb2, 0x48, 0xb0, 0xa7, 0x7a,
     0xec, 0xec, 0x19, 0x6a, 0xcc, 0xc5, 0x29, 0x73]

/-- Go 1.27.0 crypto/internal/fips140/ecdh/ecdh.go:52,102–117. -/
def p384 (next orderStorage : Nat) (order : List (BitVec 8)) : NistCurve × Nat :=
  (⟨next, "P-384", .p384, orderStorage, order⟩, next + 1)

theorem p384_nextAllocation (next storage : Nat) (order : List (BitVec 8)) :
    (p384 (p384 next storage order).2 storage order).1.allocation ≠
      (p384 next storage order).1.allocation := by simp [p384]

theorem p384_orderShared (next storage : Nat) (order : List (BitVec 8)) :
    (p384 next storage order).1.orderStorage = storage ∧
      (p384 next storage order).1.order = order := ⟨rfl, rfl⟩

def p521Order : List (BitVec 8) :=
  [0x01] ++ List.replicate 32 0xff ++
    [0xfa, 0x51, 0x86, 0x87, 0x83, 0xbf, 0x2f, 0x96, 0x6b,
     0x7f, 0xcc, 0x01, 0x48, 0xf7, 0x09, 0xa5, 0xd0,
     0x3b, 0xb5, 0xc9, 0xb8, 0x89, 0x9c, 0x47, 0xae,
     0xbb, 0x6f, 0xb7, 0x1e, 0x91, 0x38, 0x64, 0x09]

/-- Go 1.27.0 crypto/internal/fips140/ecdh/ecdh.go:53,119–136. -/
def p521 (next orderStorage : Nat) (order : List (BitVec 8)) : NistCurve × Nat :=
  (⟨next, "P-521", .p521, orderStorage, order⟩, next + 1)

theorem p521_nextAllocation (next storage : Nat) (order : List (BitVec 8)) :
    (p521 (p521 next storage order).2 storage order).1.allocation ≠
      (p521 next storage order).1.allocation := by simp [p521]

theorem p521_orderShared (next storage : Nat) (order : List (BitVec 8)) :
    (p521 next storage order).1.orderStorage = storage ∧
      (p521 next storage order).1.order = order := ⟨rfl, rfl⟩

def p224Order : List (BitVec 8) :=
  List.replicate 14 0xff ++
    [0x16, 0xa2, 0xe0, 0xb8, 0xf0, 0x3e, 0x13, 0xdd,
     0x29, 0x45, 0x5c, 0x5c, 0x2a, 0x3d]

/-- Go 1.27.0 crypto/internal/fips140/ecdh/ecdh.go:50,72–85. -/
def p224 (next orderStorage : Nat) (order : List (BitVec 8)) : NistCurve × Nat :=
  (⟨next, "P-224", .p224, orderStorage, order⟩, next + 1)

theorem p224_nextAllocation (next storage : Nat) (order : List (BitVec 8)) :
    (p224 (p224 next storage order).2 storage order).1.allocation ≠
      (p224 next storage order).1.allocation := by simp [p224]

theorem p224_orderShared (next storage : Nat) (order : List (BitVec 8)) :
    (p224 next storage order).1.orderStorage = storage ∧
      (p224 next storage order).1.order = order := ⟨rfl, rfl⟩

end GoLean.Crypto.Internal.Fips140.Ecdh
