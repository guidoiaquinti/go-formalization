namespace GoLean.Database.Sql.Driver

inductive Scalar where
  | nullValue | signed (n : Int) | boolean (b : Bool)
  | bytes (b : Option (List Nat)) | text (b : List Nat)
  | floating (bits : Nat) | decimal
  deriving Repr

inductive DefaultInput where
  | accepted (value : Scalar)
  | valuer (result : Except String (Option Scalar))
  | uuid (text : List Nat)
  | nilPointer
  | pointer (child : DefaultInput)
  | signed (n : Int)
  | unsigned (n : BitVec 64) (checkHighBit : Bool)
  | floating (widenedBits : Nat)
  | boolean (b : Bool)
  | bytes (b : Option (List Nat))
  | text (b : List Nat)
  | unsupported

def defaultConvert : DefaultInput → Except String Scalar
  | .accepted v => .ok v
  | .valuer (.error e) => .error e
  | .valuer (.ok none) => .error "valuer-type"
  | .valuer (.ok (some v)) => .ok v
  | .uuid b | .text b => .ok (.text b)
  | .nilPointer => .ok .nullValue
  | .pointer child => defaultConvert child
  | .signed n => .ok (.signed n)
  | .unsigned n checkHighBit =>
    if checkHighBit && n.toNat ≥ 2^63 then .error "high-bit" else .ok (.signed n.toInt)
  | .floating bits => .ok (.floating bits)
  | .boolean b => .ok (.boolean b)
  | .bytes b => .ok (.bytes b)
  | .unsupported => .error "unsupported"

theorem defaultConvert_pointer (input : DefaultInput) :
    defaultConvert (.pointer input) = defaultConvert input := rfl

theorem defaultConvert_accepted (value : Scalar) :
    defaultConvert (.accepted value) = .ok value := rfl

end GoLean.Database.Sql.Driver
