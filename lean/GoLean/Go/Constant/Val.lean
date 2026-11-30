import GoLean.Go.Constant.StringValues

namespace GoLean.Go.Constant

/-- The dynamic cases of Go 1.27.0 src/go/constant/value.go:591–607.
    Reference IDs represent the exact stored big-number backing pointers. -/
inductive ValInput where
  | bool (value : Bool)
  | string (tree : Option StringTree)
  | int64 (value : Int)
  | bigInt (id : Option Nat)
  | bigRat (id : Option Nat)
  | bigFloat (id : Option Nat)
  | complex
  | unknown
  | nilValue

inductive ValOutput where
  | bool (value : Bool)
  | string (value : StringBytes) (flattened : StringTree)
  | int64 (value : Int)
  | bigInt (id : Option Nat)
  | bigRat (id : Option Nat)
  | bigFloat (id : Option Nat)
  | nilInterface

def constantVal : ValInput → Except StringFault ValOutput
  | .bool b => .ok (.bool b)
  | .string tree => do
    let (bytes, flattened) ← stringTreeString tree
    return .string bytes flattened
  | .int64 n => .ok (.int64 n)
  | .bigInt id => .ok (.bigInt id)
  | .bigRat id => .ok (.bigRat id)
  | .bigFloat id => .ok (.bigFloat id)
  | .complex | .unknown | .nilValue => .ok .nilInterface

theorem constantVal_bigInt (id : Option Nat) :
    constantVal (.bigInt id) = .ok (.bigInt id) := rfl

theorem constantVal_bigRat (id : Option Nat) :
    constantVal (.bigRat id) = .ok (.bigRat id) := rfl

theorem constantVal_bigFloat (id : Option Nat) :
    constantVal (.bigFloat id) = .ok (.bigFloat id) := rfl

theorem constantVal_complex : constantVal .complex = .ok .nilInterface := rfl

theorem constantVal_string_nil : constantVal (.string none) = .error .nilReceiver := rfl

end GoLean.Go.Constant
