namespace GoLean.Reflect.FNV1

/-- Go 1.27.0 reflect/type.go:1451–1456. Multiply modulo 2^32 before
XORing the zero-extended byte. -/
def fnv1 (seed : BitVec 32) (bytes : List (BitVec 8)) : BitVec 32 :=
  bytes.foldl (fun hash byte => (hash * 16777619) ^^^ byte.zeroExtend 32) seed

theorem fnv1_empty (seed : BitVec 32) : fnv1 seed [] = seed := rfl

theorem fnv1_cons (seed : BitVec 32) (byte : BitVec 8) (rest : List (BitVec 8)) :
    fnv1 seed (byte :: rest) =
      fnv1 ((seed * 0x01000193) ^^^ byte.zeroExtend 32) rest := rfl

theorem fnv1_append (seed : BitVec 32) (left right : List (BitVec 8)) :
    fnv1 seed (left ++ right) = fnv1 (fnv1 seed left) right := by
  simp [fnv1, List.foldl_append]

end GoLean.Reflect.FNV1
