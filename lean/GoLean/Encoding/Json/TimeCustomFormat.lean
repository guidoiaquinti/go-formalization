namespace GoLean.Encoding.Json

-- The uint64 base is compared with the unsigned native-word maximum.
-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/v2/arshal_time.go#L280-L286
-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/v2/arshal_time.go#L364-L366
def timeHasCustomFormat (width : Nat) (base : BitVec 64) : Bool :=
  base.toNat == 2 ^ width - 1

theorem timeHasCustomFormat_iff (width : Nat) (base : BitVec 64) :
    timeHasCustomFormat width base = true ↔ base.toNat = 2 ^ width - 1 := by
  simp [timeHasCustomFormat]

end GoLean.Encoding.Json
