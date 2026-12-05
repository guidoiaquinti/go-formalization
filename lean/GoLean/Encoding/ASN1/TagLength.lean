import GoLean.Encoding.ASN1.OID
import GoLean.Encoding.ASN1.PrimitiveValues

namespace GoLean.Encoding.ASN1

structure TLVHeader where
  tagClass : Nat
  compound : Bool
  tag : Nat
  length : Nat

private def countLength (n : Nat) : Nat → Nat
  | 0 => 1
  | fuel + 1 => if n ≤ 255 then 1 else countLength (n/256) fuel + 1

/-- Go 1.27.0 marshal.go:239–246, for nonnegative native lengths. -/
def lengthLength (n : Nat) : Nat := countLength n 7

/-- Go 1.27.0 marshal.go:229–237. -/
def appendLength (dst : List Nat) (n : Nat) : List Nat :=
  dst ++ ((List.range (lengthLength n)).reverse.map fun i => n / 256^i % 256)

/-- Go 1.27.0 marshal.go:248–272. -/
def appendTagAndLength (dst : List Nat) (t : TLVHeader) : List Nat :=
  let first := t.tagClass*64 + (if t.compound then 32 else 0)
  let tag := if t.tag < 31 then dst ++ [first+t.tag]
    else appendBase128Int (dst ++ [first+31]) t.tag
  if t.length < 128 then tag ++ [t.length]
  else appendLength (tag ++ [128+lengthLength t.length]) t.length

private def readLong (n length : Nat) (data : List Nat) : Except String Nat :=
  match n, data with
  | 0, _ => .ok length
  | _+1, [] => .error "truncated tag or length"
  | remaining+1, b :: tail =>
    if length ≥ 2^23 then .error "length too large"
    else
      let combined := length*256+b
      if combined = 0 then .error "superfluous leading zeros in length"
      else readLong remaining combined tail

/-- Go 1.27.0 asn1.go:555–622. The parser stops at the end of the header. -/
def parseTagAndLength (data : List Nat) (offset : Nat) : Except String (TLVHeader × Nat) := do
  let some first := data[offset]? | throw "internal error in parseTagAndLength"
  let number := first%32
  let (tag, next) ← if number = 31 then parseBase128Int data (offset+1)
    else pure (number,offset+1)
  if number = 31 && tag < 31 then throw "non-minimal tag"
  let some lengthByte := data[next]? | throw "truncated tag or length"
  let size := next+1
  let tagClass := first/64
  let compound := first%64 ≥ 32
  if lengthByte < 128 then return (⟨tagClass,compound,tag,lengthByte⟩,size)
  let width := lengthByte-128
  if width = 0 then throw "indefinite length found (not DER)"
  let length ← readLong width 0 (data.drop size)
  if length < 128 then throw "non-minimal length"
  return (⟨tagClass,compound,tag,length⟩,size+width)

theorem lengthLength_zero : lengthLength 0 = 1 := rfl
theorem appendLength_length (dst : List Nat) (n : Nat) :
    (appendLength dst n).length = dst.length + lengthLength n := by simp [appendLength]
theorem appendTagAndLength_boundary :
    appendTagAndLength [] ⟨2,true,31,128⟩ = [191,31,129,128] := rfl
theorem parseTagAndLength_boundary :
    parseTagAndLength [191,31,129,128] 0 = .ok (⟨2,true,31,128⟩,4) := rfl

end GoLean.Encoding.ASN1
