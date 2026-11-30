namespace GoLean.Encoding.Json.StringPool

structure Slice where
  isNil : Bool
  length : Nat
  backing : List Nat

def getStrings (s : Slice) (n : Nat) : Slice :=
  if s.backing.length < n then ⟨false, n, List.replicate n 0⟩
  else { s with length := n }

def putStrings (s : Slice) : Slice :=
  if s.backing.length > 1024 then ⟨true, 0, []⟩
  else { s with backing := List.replicate s.length 0 ++ s.backing.drop s.length }

theorem getStrings_growth :
    (getStrings ⟨false, 1, [7]⟩ 2).backing = [0,0] := rfl
theorem putStrings_preservesDormant :
    (putStrings ⟨false, 1, [1,2]⟩).backing = [0,2] := rfl

end GoLean.Encoding.Json.StringPool
