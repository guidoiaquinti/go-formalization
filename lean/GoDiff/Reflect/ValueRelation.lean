import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.ValueRelation

open GoLean.Reflect

private def text (variant : Nat) : List Nat :=
  if variant == 0 then [] else if variant == 1 then [65] else if variant == 2 then [195,169] else [255]

private def bytes (variant : Nat) : List Nat :=
  if variant < 2 then [] else if variant == 2 then [65,195,169] else [255,50]

private def num (variant : Nat) (x : Int) : Int := if variant == 0 then 0 else x

private def rel (shape variant : Nat) (x : Int) : RelValue :=
  match shape with
  | 0 => .invalid
  | 1 => .number 1 (if variant % 2 == 0 then 0 else 1)
  | 2 | 3 => .number shape (num variant x)
  | 4 => .float (if variant < 2 then 0 else x) (variant == 2)
  | 5 => .text (text variant)
  | 6 | 7 | 9 | 10 => .opaque shape (variant == 0)
  | 8 => .pointer variant
  | 11 => .iface (if variant == 0 then none else if variant == 1 then some (.opaque 6 true)
    else if variant == 2 then some (.number 2 x) else some (.pointer 1))
  | 12 | 13 =>
    let nested := if variant == 0 then none else if variant == 1 then some (.opaque 6 true)
      else if variant == 2 then some (.number 2 x) else some (.pointer 1)
    if shape == 12 then .array 12 20 true [.iface (some (.number 2 (num variant x))),.iface nested]
    else .aggregate 13 [.number 2 (num variant x),.iface nested]
  | 14 => .array 14 23 false []
  | 15 => .array 15 14 true [.float 0 false,.float (if variant < 2 then 0 else x) (variant == 2)]
  | 16 => .array 16 25 false []
  | 17 => .array 17 17 false []
  | 18 => .array 18 25 true []
  | 19 => .aggregate 19 [.number 2 x,.opaque 6 (variant == 0)]
  | 20 => .array 20 25 false [
    .aggregate 19 [.number 2 x,.opaque 6 (variant == 0)],
    .aggregate 19 [.number 2 0,.opaque 6 true]]
  | 21 => .array 21 20 true []
  | 23 => .aggregate 23 [.array 24 6 false [.opaque 6 true, .opaque 6 (variant != 1)],
      .iface (if variant == 2 then some (.opaque 6 true) else none)]
  | _ => .aggregate 22 [.opaque 6 (variant == 0),.number 2 x]

private def outcome (r : Except String α) (showFn : α → String) : String :=
  match r with
  | .error msg => "!" ++ msg
  | .ok a => showFn a

def main : IO Unit := runTuple fun row => do
  match row with
  | [s,t,v,w,x,y,target] =>
    let a := rel s.toNat v.toNat x
    let b := rel t.toNat w.toNat y
    let data := if s == 5 then text v.toNat else bytes v.toNat
    let converted := valueConvert s.toNat target.toNat (num v.toNat x) v.toNat data
    return s!"{outcome converted (fun r => s!"{r.target}:{r.storage}:{r.isNil}:{r.payload}")}|{valueComparable 8 a}|{outcome (valueEqual a b) toString}|{outcome (valueIsZero a) toString}"
  | [s,t,v,w,x,y] =>
    let a := rel s.toNat v.toNat x
    let b := rel t.toNat w.toNat y
    return s!"{valueComparable 8 a}|{outcome (valueEqual a b) toString}"
  | [s,v] => return outcome (valueIsZero (rel s.toNat v.toNat 0)) toString
  | _ => throw (IO.userError "expected Value relation profile")
