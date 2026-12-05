namespace GoLean.Fmt

/-- State observations from Go 1.27.0 fmt/print.go:176–194. The flag mask
projects minus, plus, plusV, sharp, sharpV, space and zero in that order. -/
structure PPState where
  width : Int
  precision : Int
  widthPresent : Bool
  precisionPresent : Bool
  flags : Nat

def ppWidth (s : PPState) : Int × Bool := (s.width,s.widthPresent)

def ppPrecision (s : PPState) : Int × Bool := (s.precision,s.precisionPresent)

def ppFlag (s : PPState) (flag : Int) : Bool :=
  match flag with
  | 45 => s.flags.testBit 0
  | 43 => s.flags.testBit 1 || s.flags.testBit 2
  | 35 => s.flags.testBit 3 || s.flags.testBit 4
  | 32 => s.flags.testBit 5
  | 48 => s.flags.testBit 6
  | _ => false

theorem ppWidth_absent (s : PPState) (h : s.widthPresent = false) :
    ppWidth s = (s.width,false) := by simp [ppWidth,h]

theorem ppPrecision_absent (s : PPState) (h : s.precisionPresent = false) :
    ppPrecision s = (s.precision,false) := by simp [ppPrecision,h]

theorem ppFlag_plusV (s : PPState) (h : s.flags.testBit 2 = true) :
    ppFlag s 43 = true := by simp [ppFlag,h]

end GoLean.Fmt
