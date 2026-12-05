import GoLean.Strconv.ParseBool

namespace GoLean.Database.Sql.Driver

inductive BoolInput where
  | boolean (value : Bool)
  | integer (value : Int)
  | text (bytes : List UInt8)
  | unsupported

def convertBool : BoolInput → Option Bool
  | .boolean b => some b
  | .integer n => if n = 0 then some false else if n = 1 then some true else none
  | .text bytes =>
    let (b, err) := GoLean.Strconv.parseBool bytes
    if err.isNone then some b else none
  | .unsupported => none

def boolString : String := "Bool"

theorem convertBool_boolean (b : Bool) : convertBool (.boolean b) = some b := rfl
theorem boolString_value : boolString = "Bool" := rfl

end GoLean.Database.Sql.Driver
