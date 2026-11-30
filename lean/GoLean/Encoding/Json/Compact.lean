namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/v2_indent.go:49–62. The formatter result
represents bytes in the available buffer before logical publication. -/
def compact (prefixBytes : List Nat) (formatted : Except ε (List Nat)) :
    List Nat × Except ε Unit :=
  match formatted with
  | .ok bytes => (prefixBytes ++ bytes, .ok ())
  | .error err => (prefixBytes, .error err)

theorem compact_success (prefixBytes bytes : List Nat) :
    compact (ε := ε) prefixBytes (.ok bytes) = (prefixBytes ++ bytes, .ok ()) := rfl

theorem compact_failure (prefixBytes : List Nat) (err : ε) :
    compact prefixBytes (.error err) = (prefixBytes, .error err) := rfl

end GoLean.Encoding.Json
