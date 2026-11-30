namespace GoLean.Compiler.TypeBits

inductive Layout where
  | scalar
  | pointer
  | string
  | slice
  | iface
  | pair (first : Layout) (offset : Nat) (second : Layout)
  | array (length stride : Nat) (elem : Layout)

def pointerSlots : Layout → List Nat
  | .scalar => []
  | .pointer | .string | .slice => [0]
  | .iface => [1]
  | .pair first off second => pointerSlots first ++ (pointerSlots second).map (off + ·)
  | .array length stride elem =>
    let slots := pointerSlots elem
    (List.range length).flatMap fun i => slots.map (i * stride + ·)

def typeBitsSetCore (layout : Layout) (byteOffset wordSize : Nat) (existing : BitVec 64) : BitVec 64 :=
  (pointerSlots layout).foldl (fun dst slot =>
    dst ||| ((1 : BitVec 64) <<< (byteOffset / wordSize + slot))) existing

def typeBitsSet (layout : Layout) (byteOffset wordSize : Nat) (existing : BitVec 64) : BitVec 64 :=
  typeBitsSetCore layout byteOffset wordSize existing

def typeBitsSetNoCheck (layout : Layout) (byteOffset wordSize : Nat) (existing : BitVec 64) : BitVec 64 :=
  typeBitsSetCore layout byteOffset wordSize existing

theorem typeBitsSetCore_interface (m : BitVec 64) :
    typeBitsSetCore .iface 0 8 m = (m ||| 2) := rfl

theorem typeBitsSet_array :
    typeBitsSet (.array 2 2 .iface) 0 8 0 = 10 := by decide

theorem typeBitsSetNoCheck_scalar (m : BitVec 64) :
    typeBitsSetNoCheck .scalar 3 8 m = m := rfl

end GoLean.Compiler.TypeBits
