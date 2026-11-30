import GoLean.Go.Constant.Integer

namespace GoLean.Go.Constant

/-- The operator domain of Go 1.27.0 go/constant/value.go:1307–1355. -/
inductive ShiftOp where
  | left
  | right
  | other (name : String)
  deriving DecidableEq

private def shiftInteger (small : Bool) (signed : Int) (op : ShiftOp) (count : Nat) :
    Except String IntegerValue :=
  match op with
  | .left => .ok (makeInt (signed * 2 ^ count))
  | .right =>
    let shifted := signed / 2 ^ count
    .ok (if small then .small (BitVec.ofInt 64 shifted) else makeInt shifted)
  | .other name => .error s!"invalid shift {signed} {name} {count}"

def shift (v : IntegerValue) (op : ShiftOp) (count : Nat) : Except String IntegerValue :=
  match v with
  | .unknown => .ok .unknown
  | .small w => if count == 0 then .ok v else shiftInteger true w.toInt op count
  | .large n => if count == 0 then .ok v else shiftInteger false n op count
  | .other => .error "unsupported constant kind"

inductive Comparison where
  | eq | ne | lt | le | gt | ge
  | other (name : String)
  deriving DecidableEq

def cmpZero (x : Int) : Comparison → Except String Bool
  | .eq => .ok (x == 0)
  | .ne => .ok (x != 0)
  | .lt => .ok (x < 0)
  | .le => .ok (x ≤ 0)
  | .gt => .ok (0 < x)
  | .ge => .ok (0 ≤ x)
  | .other name => .error s!"invalid comparison {x} {name} 0"

theorem shift_small_zero (word : BitVec 64) (op : ShiftOp) :
    shift (.small word) op 0 = .ok (.small word) := rfl

theorem shift_negative_rounds_down :
    shift (.small (BitVec.ofInt 64 (-3))) .right 1 = .ok (.small (BitVec.ofInt 64 (-2))) := by
  rfl

theorem cmpZero_lt (x : Int) : cmpZero x .lt = .ok (decide (x < 0)) := rfl

end GoLean.Go.Constant
