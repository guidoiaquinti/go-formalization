import GoLean.Strconv.ParseIntegers

namespace GoLean.Database.Sql.Driver

inductive Int32Input where
  | integer (value : Int)
  | text (bytes : List Nat)
  | unsupported

def convertInt32 (nativeWidth : Nat) : Int32Input → Option Int
  | .integer value =>
    if -2147483648 ≤ value ∧ value ≤ 2147483647 then some value else none
  | .text bytes =>
    let (value, status) := GoLean.Strconv.ParseIntegers.atoi nativeWidth bytes
    if status = .ok then some value else none
  | .unsupported => none

theorem convertInt32_integer (width : Nat) (value : Int) :
    convertInt32 width (.integer value) = some value ↔
      -2147483648 ≤ value ∧ value ≤ 2147483647 := by
  by_cases h : -2147483648 ≤ value ∧ value ≤ 2147483647 <;> simp [convertInt32, h]

end GoLean.Database.Sql.Driver
