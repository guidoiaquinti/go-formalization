import GoLean.Strings.Compare

namespace GoLean.Runtime.StringOrder

inductive Operand where
  | first
  | second
  deriving DecidableEq

abbrev Bytes := List (BitVec 8)

/-- runtime/minmax.go:9. The strict comparison keeps the first operand on ties. -/
def strmin (x y : Bytes) : Operand :=
  if GoLean.Strings.compare y x = -1 then .second else .first

/-- runtime/minmax.go:16. The strict comparison keeps the first operand on ties. -/
def strmax (x y : Bytes) : Operand :=
  if GoLean.Strings.compare y x = 1 then .second else .first

private def unsigned (s : Bytes) := s.map fun b => (b.toNat : Int)

theorem strmin_second (x y : Bytes) :
    strmin x y = .second ↔ unsigned y < unsigned x := by
  simp [strmin, unsigned, (GoLean.Strings.compare_spec y x).1]

theorem strmax_second (x y : Bytes) :
    strmax x y = .second ↔ unsigned x < unsigned y := by
  simp [strmax, unsigned, (GoLean.Strings.compare_spec y x).2.2]

theorem strmin_tie (s : Bytes) : strmin s s = .first := by
  simp [strmin, (GoLean.Strings.compare_spec s s).1]

theorem strmax_tie (s : Bytes) : strmax s s = .first := by
  simp [strmax, (GoLean.Strings.compare_spec s s).2.2]

end GoLean.Runtime.StringOrder
