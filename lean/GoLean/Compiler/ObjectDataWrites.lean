namespace GoLean.Compiler.ObjectDataWrites

/-- Pinned Go 1.27.0 cmd/internal/obj/data.go prepwrite, Grow and WriteInt
    on ordinary non-FIPS symbol storage. Kind tags: unknown, bss, no-pointer
    bss, data, no-pointer data. -/
structure DataSymbol where
  bytes : List Nat
  size : Nat
  kind : Nat

private def place (s : DataSymbol) (off : Nat) (data : List Nat) : DataSymbol × Nat :=
  let next := off + data.length
  let padding := List.replicate (off - s.bytes.length) 0
  let bytes := s.bytes.take off ++ padding ++ data ++ s.bytes.drop next
  let kind := if s.kind ≤ 1 then 3 else if s.kind == 2 then 4 else s.kind
  (⟨bytes,max s.size next,kind⟩,next)

/-- Pinned cmd/compile/internal/objw/objw.go:17–58.
    The caller supplies a valid offset and a supported width. -/
def writeUintN (s : DataSymbol) (off value width : Nat) (bigEndian : Bool) : DataSymbol × Nat :=
  let lowFirst := (List.range width).map fun i => value / 256^i % 256
  place s off (if bigEndian then lowFirst.reverse else lowFirst)

def writeUint8 (s : DataSymbol) (off value : Nat) := writeUintN s off value 1 false
def writeUint16 (s : DataSymbol) (off value : Nat) (bigEndian : Bool) := writeUintN s off value 2 bigEndian
def writeUint32 (s : DataSymbol) (off value : Nat) (bigEndian : Bool) := writeUintN s off value 4 bigEndian
def writeUintptr (s : DataSymbol) (off value ptrBytes : Nat) (bigEndian : Bool) :=
  writeUintN s off value ptrBytes bigEndian

def writeBool (s : DataSymbol) (off : Nat) (value : Bool) :=
  writeUint8 s off (if value then 1 else 0)

private def base128 : Nat → Nat → List Nat
  | 0, _ => []
  | fuel + 1, value =>
    if value < 128 then [value]
    else (value % 128 + 128) :: base128 fuel (value / 128)

def writeUvarint (s : DataSymbol) (off value : Nat) : DataSymbol × Nat :=
  place s off (base128 10 value)

private def fresh : DataSymbol := ⟨[],0,0⟩

theorem writeUintN_big : writeUintN fresh 0 0x1234 2 true = (⟨[18,52],2,3⟩,2) := rfl
theorem writeUint8_gap : writeUint8 fresh 2 255 = (⟨[0,0,255],3,3⟩,3) := rfl
theorem writeUint16_little : writeUint16 fresh 0 0x1234 false = (⟨[52,18],2,3⟩,2) := rfl
theorem writeUint32_low : writeUint32 fresh 0 0x1020304 true = (⟨[1,2,3,4],4,3⟩,4) := rfl
theorem writeUintptr_width : writeUintptr fresh 0 0x102030405 4 true = (⟨[2,3,4,5],4,3⟩,4) := rfl
theorem writeBool_false : writeBool fresh 0 false = (⟨[0],1,3⟩,1) := rfl
theorem writeUvarint_boundary : writeUvarint fresh 0 128 = (⟨[128,1],2,3⟩,2) := rfl

end GoLean.Compiler.ObjectDataWrites
