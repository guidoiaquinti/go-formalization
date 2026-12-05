import GoLean.Encoding.ASN1.OID

namespace GoLean.Encoding.ASN1

private def copyPrefix (contents dst : List Nat) : List Nat :=
  contents ++ dst.drop contents.length

private def lengthCalls (children : List (List Nat)) : List Nat :=
  (List.range children.length).map (· * 2)

/-- The extra observation records Len callbacks as even numbers and Encode as odd. -/
def multiEncoderLen (children : List (List Nat)) : Nat × List Nat :=
  ((children.map List.length).sum, lengthCalls children)

/-- Go 1.27.0 marshal.go:75–81. -/
def multiEncoderEncode (children : List (List Nat)) (dst : List Nat) : List Nat × List Nat :=
  (copyPrefix children.flatten dst, (List.range children.length).flatMap fun i => [2*i+1,2*i])

def setEncoderLen (children : List (List Nat)) : Nat × List Nat :=
  ((children.map List.length).sum, lengthCalls children)

private def octetsLE : List Nat → List Nat → Bool
  | [], _ => true
  | _ :: _, [] => false
  | a :: as, b :: bs => if a = b then octetsLE as bs else a < b

/-- Go 1.27.0 marshal.go:93–122. Encode each complete TLV before sorting;
the destination receives those TLVs in unsigned lexicographic byte order. -/
def setEncoderEncode (children : List (List Nat)) (dst : List Nat) : List Nat × List Nat :=
  (copyPrefix (children.mergeSort octetsLE).flatten dst,
    (List.range children.length).flatMap fun i => [2*i,2*i+1])

/-- Go 1.27.0 marshal.go:131–138. The tag and body are already constructed. -/
def taggedEncoderLen (header body : List Nat) : Nat × List Nat :=
  (header.length + body.length, [0,2])

def taggedEncoderEncode (header body dst : List Nat) : List Nat × List Nat :=
  (copyPrefix (header ++ body) dst, [1,0,3])

/-- Go 1.27.0 marshal.go:288–301. The first combined component fits the
native int and all arcs are nonnegative. -/
def oidEncoderLen : List Nat → Nat
  | a :: b :: rest => (base128IntLength (40*a+b)) + (rest.map base128IntLength).sum
  | _ => 0

def oidEncoderEncode (arcs dst : List Nat) : List Nat :=
  copyPrefix ((makeObjectIdentifier arcs).toOption.getD []) dst

theorem multiEncoderLen_empty : multiEncoderLen [] = (0, []) := rfl
theorem multiEncoderEncode_empty (dst : List Nat) : multiEncoderEncode [] dst = (dst, []) := rfl
theorem setEncoderLen_empty : setEncoderLen [] = (0, []) := rfl
theorem setEncoderEncode_sort :
    setEncoderEncode [[4,1,7],[4,1,3]] [0,0,0,0,0,0,250] =
      ([4,1,3,4,1,7,250],[0,1,2,3]) := by
  simp only [setEncoderEncode, List.mergeSort_pair]
  rfl
theorem taggedEncoderLen_parts (header body : List Nat) :
    (taggedEncoderLen header body).1 = header.length + body.length := rfl
theorem taggedEncoderEncode_emptyBody (header dst : List Nat) :
    (taggedEncoderEncode header [] dst).1 = header ++ dst.drop header.length := by
  simp [taggedEncoderEncode, copyPrefix]
theorem oidEncoderLen_boundary : oidEncoderLen [2,48] = 2 := rfl
theorem oidEncoderEncode_boundary :
    oidEncoderEncode [2,48] [0,0,250] = [129,0,250] := rfl

end GoLean.Encoding.ASN1
