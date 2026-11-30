namespace GoLean.Runtime.PageBits

abbrev Bitmap := List UInt64

private def atBlock (b : Bitmap) (i : Nat) (f : UInt64 → UInt64) : Bitmap :=
  b.zipIdx.map fun (word, k) => if k == i / 64 then f word else word

private def rangeMask (i n block : Nat) : UInt64 :=
  let lo := max i (block * 64)
  let hi := min (i + n) ((block + 1) * 64)
  (((2 ^ (hi - lo)) - 1) <<< (lo - block * 64)).toUInt64

def block64 (b : Bitmap) (i : Nat) : UInt64 := b[i / 64]?.getD 0

def get (b : Bitmap) (i : Nat) : UInt64 :=
  (block64 b i >>> (i % 64).toUInt64) &&& 1

def set (b : Bitmap) (i : Nat) : Bitmap :=
  atBlock b i (· ||| ((1 : UInt64) <<< (i % 64).toUInt64))

def clear (b : Bitmap) (i : Nat) : Bitmap :=
  atBlock b i (· &&& ~~~((1 : UInt64) <<< (i % 64).toUInt64))

def setRange (b : Bitmap) (i n : Nat) : Bitmap :=
  b.zipIdx.map fun (word, k) => word ||| rangeMask i n k

def clearRange (b : Bitmap) (i n : Nat) : Bitmap :=
  b.zipIdx.map fun (word, k) => word &&& ~~~(rangeMask i n k)

def setAll (b : Bitmap) : Bitmap := b.map fun _ => 0xffffffffffffffff

def clearAll (b : Bitmap) : Bitmap := b.map fun _ => 0

def setBlock64 (b : Bitmap) (i : Nat) (mask : UInt64) : Bitmap :=
  atBlock b i (· ||| mask)

def clearBlock64 (b : Bitmap) (i : Nat) (mask : UInt64) : Bitmap :=
  atBlock b i (· &&& ~~~mask)

def popcntRange (b : Bitmap) (i n : Nat) : Nat :=
  (List.range n).foldl (fun total delta => total + (get b (i + delta)).toNat) 0

def allocRange := setRange
def allocAll := setAll
def free1 := clear
def free := clearRange
def freeAll := clearAll
def pages64 := block64
def allocPages64 := setBlock64

theorem block64_boundary : block64 [7, 11] 64 = 11 := rfl
theorem get_high : get [0x8000000000000000] 63 = 1 := rfl
theorem set_boundary : set [0, 0] 64 = [0, 1] := rfl
theorem clear_boundary : clear [7, 3] 64 = [7, 2] := rfl
theorem setRange_cross : setRange [0, 0] 63 2 = [0x8000000000000000, 1] := rfl
theorem clearRange_cross : clearRange [0xffffffffffffffff, 7] 63 2 =
    [0x7fffffffffffffff, 6] := rfl
theorem setAll_size (b : Bitmap) : (setAll b).length = b.length := by simp [setAll]
theorem clearAll_size (b : Bitmap) : (clearAll b).length = b.length := by simp [clearAll]
theorem setBlock64_or : setBlock64 [7, 2] 70 1 = [7, 3] := rfl
theorem clearBlock64_mask : clearBlock64 [7, 3] 70 1 = [7, 2] := rfl
theorem popcntRange_cross : popcntRange [0x8000000000000000, 1] 63 2 = 2 := rfl
theorem allocRange_eq (b : Bitmap) (i n : Nat) : allocRange b i n = setRange b i n := rfl
theorem allocAll_eq (b : Bitmap) : allocAll b = setAll b := rfl
theorem free1_eq (b : Bitmap) (i : Nat) : free1 b i = clear b i := rfl
theorem free_eq (b : Bitmap) (i n : Nat) : free b i n = clearRange b i n := rfl
theorem freeAll_eq (b : Bitmap) : freeAll b = clearAll b := rfl
theorem pages64_eq (b : Bitmap) (i : Nat) : pages64 b i = block64 b i := rfl
theorem allocPages64_eq (b : Bitmap) (i : Nat) (v : UInt64) :
    allocPages64 b i v = setBlock64 b i v := rfl

end GoLean.Runtime.PageBits
