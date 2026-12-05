import GoLean.Encoding.Binary.VarintAppend

namespace GoLean.Reflect.NewName

open GoLean.Encoding.Binary (uvarintBytes)

abbrev Bytes := List (BitVec 8)

inductive Fault where
  | nameTooLong
  | tagTooLong

private def flags (exported tagged embedded : Bool) : BitVec 8 :=
  BitVec.ofNat 8 ((if exported then 1 else 0) + (if tagged then 2 else 0) +
    (if embedded then 8 else 0))

/-- Go 1.27.0, src/reflect/type.go:460–462 and src/internal/abi/type.go:702–737.
The wrapper delegates name encoding, retaining raw bytes and varint lengths. -/
def newName (name tag : Bytes) (exported embedded : Bool) : Except Fault Bytes :=
  if name.length ≥ 1 <<< 29 then .error .nameTooLong
  else if tag.length ≥ 1 <<< 29 then .error .tagTooLong
  else
    let hasTag := !tag.isEmpty
    let nameRecord := flags exported hasTag embedded :: uvarintBytes name.length ++ name
    .ok (nameRecord ++ if hasTag then uvarintBytes tag.length ++ tag else [])

theorem newName_untagged (name : Bytes) (exported embedded : Bool)
    (bounded : name.length < 536870912) :
    newName name [] exported embedded =
      .ok (BitVec.ofNat 8 ((if exported then 1 else 0) + (if embedded then 8 else 0)) ::
        uvarintBytes name.length ++ name) := by
  simp [newName, flags, Nat.not_le.mpr bounded]

theorem newName_tagged (name tag : Bytes) (exported embedded : Bool)
    (nameBound : name.length < 536870912) (tagBound : tag.length < 536870912)
    (nonempty : tag ≠ []) :
    newName name tag exported embedded =
      .ok (BitVec.ofNat 8 ((if exported then 1 else 0) + 2 + (if embedded then 8 else 0)) ::
        uvarintBytes name.length ++ name ++ uvarintBytes tag.length ++ tag) := by
  simp [newName, flags, Nat.not_le.mpr nameBound, Nat.not_le.mpr tagBound, nonempty, List.append_assoc]

theorem newName_rejects_long_name (name tag : Bytes) (exported embedded : Bool)
    (tooLong : 536870912 ≤ name.length) :
    newName name tag exported embedded = .error .nameTooLong := by
  simp [newName, tooLong]

theorem newName_rejects_long_tag (name tag : Bytes) (exported embedded : Bool)
    (nameBound : name.length < 536870912) (tooLong : 536870912 ≤ tag.length) :
    newName name tag exported embedded = .error .tagTooLong := by
  simp [newName, Nat.not_le.mpr nameBound, tooLong]

end GoLean.Reflect.NewName
