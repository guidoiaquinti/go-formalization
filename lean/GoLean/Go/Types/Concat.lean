namespace GoLean.Go.Types.Concat

structure SliceView where
  storage : Nat
  values : List Int

/-- Go 1.27.0, go/types/lookup.go:654–660. Copying into an initially
nil destination gives a backing array distinct from the original
array. The storage token records identity relative to this input
only, without modeling Go's allocation or slice growth schedule. -/
def concat (input : SliceView) (value : Int) : SliceView :=
  let copy : SliceView := ⟨input.storage + 1, input.values⟩
  { copy with values := copy.values ++ [value] }

theorem concat_values (input : SliceView) (value : Int) :
    (concat input value).values = input.values ++ [value] := rfl

theorem concat_separate_storage (input : SliceView) (value : Int) :
    (concat input value).storage ≠ input.storage :=
  Nat.ne_of_gt (Nat.lt_succ_self input.storage)

end GoLean.Go.Types.Concat
