namespace GoLean.Reflect.TypeBuilders

structure TypeShape where
  name : String
  size : Nat
  comparable : Bool

structure Built where
  name : String
  size : Nat

/-- Go 1.27.0 src/reflect/type.go:2655–2705. Construct observable array
metadata, checking signed length and machine address-space limits. -/
def arrayOf (width : Nat) (length : Int) (elem : TypeShape) : Except Nat Built :=
  if length < 0 then .error 1
  else if length.toNat * elem.size ≥ 2^width then .error 2
  else .ok ⟨"[" ++ toString length ++ "]" ++ elem.name, length.toNat * elem.size⟩

/-- Go 1.27.0 src/reflect/type.go:1822–1855. Check element size before
direction and parenthesize receive-only channel elements when needed. -/
def chanOf (wordBytes : Nat) (direction : Int) (elem : TypeShape) : Except Nat Built :=
  if elem.size ≥ 65536 then .error 3 else
  match direction with
  | 1 => .ok ⟨"<-chan " ++ elem.name, wordBytes⟩
  | 2 => .ok ⟨"chan<- " ++ elem.name, wordBytes⟩
  | 3 =>
    let name := if elem.name.startsWith "<" then "(" ++ elem.name ++ ")" else elem.name
    .ok ⟨"chan " ++ name, wordBytes⟩
  | _ => .error 4

/-- Go 1.27.0 src/reflect/map.go:30–63. Reject noncomparable keys. -/
def mapOf (wordBytes : Nat) (key elem : TypeShape) : Except Nat Built :=
  if !key.comparable then .error 5
  else .ok ⟨"map[" ++ key.name ++ "]" ++ elem.name, wordBytes⟩

/-- Go 1.27.0 src/reflect/type.go:1398–1438. Construct a pointer type. -/
def pointerTo (wordBytes : Nat) (elem : TypeShape) : Built :=
  ⟨"*" ++ elem.name, wordBytes⟩

/-- Go 1.27.0 src/reflect/type.go:1394. Forward to PointerTo. -/
def ptrTo (wordBytes : Nat) (elem : TypeShape) : Built := pointerTo wordBytes elem

theorem arrayOf_negative (width : Nat) (length : Int) (elem : TypeShape) (h : length < 0) :
    arrayOf width length elem = .error 1 := by simp [arrayOf, h]

theorem chanOf_large (wordBytes : Nat) (direction : Int) (elem : TypeShape) (h : 65536 ≤ elem.size) :
    chanOf wordBytes direction elem = .error 3 := by simp [chanOf, h]

theorem mapOf_noncomparable (wordBytes : Nat) (key elem : TypeShape) (h : key.comparable = false) :
    mapOf wordBytes key elem = .error 5 := by simp [mapOf, h]

theorem pointerTo_size (wordBytes : Nat) (elem : TypeShape) :
    (pointerTo wordBytes elem).size = wordBytes := rfl

theorem ptrTo_size (wordBytes : Nat) (elem : TypeShape) :
    (ptrTo wordBytes elem).size = wordBytes := rfl

end GoLean.Reflect.TypeBuilders
