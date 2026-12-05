namespace GoLean.Internal.Coverage.Pods

/-- The wrapper adds framing to the bytes produced by fmt.Fprintf. -/
def warning (formatted : List Nat) : List Nat :=
  [119, 97, 114, 110, 105, 110, 103, 58, 32] ++ formatted ++ [10]

theorem warning_length (formatted : List Nat) :
    (warning formatted).length = formatted.length + 10 := by
  simp [warning]

theorem warning_framing (formatted : List Nat) :
    warning formatted = ("warning: ".toList.map Char.toNat) ++ formatted ++ ['\n'.toNat] := rfl

end GoLean.Internal.Coverage.Pods
