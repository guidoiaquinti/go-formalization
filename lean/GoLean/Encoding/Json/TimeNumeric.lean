namespace GoLean.Encoding.Json

-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/v2/arshal_time.go#L360-L362
def timeIsNumeric (base : BitVec width) : Bool :=
  decide (0 < base.toInt)

theorem timeIsNumeric_iff (base : BitVec width) :
    timeIsNumeric base = true ↔ 0 < base.toNat ∧ 2 * base.toNat < 2 ^ width := by
  rw [timeIsNumeric, decide_eq_true_eq, BitVec.toInt_eq_toNat_cond]
  have bound := base.isLt
  split <;> omega

end GoLean.Encoding.Json
