import GoLean.Runtime.ErrorFormat

namespace GoLean.Runtime.BoundsFormat

open GoLean.Runtime.ErrorFormat (itoa errorString)

/-- Go 1.27.0 src/runtime/error.go:173–181. For signed input the magnitude
also represents the signed-minimum bit pattern after Go's wrapped negation. -/
def appendIntStr (initial : String) (value : Int) (signed : Bool) : String :=
  let negative := signed && value < 0
  let digits := if negative then value.natAbs else (value % (2 ^ 64)).toNat
  initial ++ (if negative then "-" else "") ++ (itoa 20 digits).2

def boundsError (code : Nat) (x : Int) (y : Nat) (signed : Bool) : String :=
  let xv := appendIntStr "" x signed
  let yv := appendIntStr "" (Int.ofNat y) true
  let negative := signed && x < 0
  let slice := "slice bounds out of range "
  let length := " with length " ++ yv
  let capacity := " with capacity " ++ yv
  errorString <| match code with
  | 0 => "index out of range [" ++ xv ++ "]" ++ (if negative then "" else length)
  | 1 => slice ++ "[:" ++ xv ++ "]" ++ (if negative then "" else length)
  | 2 => slice ++ "[:" ++ xv ++ "]" ++ (if negative then "" else capacity)
  | 3 => slice ++ "[" ++ xv ++ ":" ++ (if negative then "" else yv) ++ "]"
  | 4 => slice ++ "[::" ++ xv ++ "]" ++ (if negative then "" else length)
  | 5 => slice ++ "[::" ++ xv ++ "]" ++ (if negative then "" else capacity)
  | 6 => slice ++ "[:" ++ xv ++ ":" ++ (if negative then "" else yv) ++ "]"
  | 7 => slice ++ "[" ++ xv ++ ":" ++ (if negative then "" else yv) ++ ":]"
  | _ => "cannot convert slice with length " ++ yv ++ " to array or pointer to array with length " ++ xv

structure AddressError where
  message : String
  address : Nat

def address (e : AddressError) : Nat := e.address
def addressError (e : AddressError) : String := errorString e.message
def boundsRuntimeError (_code : Nat) : Unit := ()
def addressRuntimeError (_e : AddressError) : Unit := ()
def plainRuntimeError (_message : String) : Unit := ()

theorem append_zero (initial : String) : appendIntStr initial 0 true = initial ++ "0" := by
  simp [appendIntStr, GoLean.Runtime.ErrorFormat.itoa_zero]
theorem bounds_negative_index (y : Nat) : boundsError 0 (-1) y true =
    "runtime error: index out of range [-1]" := rfl
theorem address_stored (e : AddressError) : address e = e.address := rfl
theorem address_text (e : AddressError) : addressError e = "runtime error: " ++ e.message := rfl
theorem bounds_marker (code : Nat) : boundsRuntimeError code = () := rfl
theorem address_marker (e : AddressError) : addressRuntimeError e = () := rfl
theorem plain_marker (message : String) : plainRuntimeError message = () := rfl

end GoLean.Runtime.BoundsFormat
