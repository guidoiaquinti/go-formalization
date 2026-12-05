import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.ValueCapabilities

open GoLean.Reflect

private def report (result : Except String α) (success : α → String) : String :=
  match result with
  | .error msg => "!" ++ msg
  | .ok value => success value

def main : IO Unit := runTuple fun row => do
  let [kind, element, route, variant, target, extent] := row
    | throw (IO.userError "expected reflection capability profile")
  let kind := kind.toNat
  let element := element.toNat
  let length := if kind == 17 then 3 else [0,0,1,3,5][variant.toNat]?.getD 0
  let addressable := route != 0 && kind != 0
  let ro := route == 2 && kind != 0
  let byteLength := if kind == 17 || kind == 23 then length else 0
  let values := (List.range byteLength).map (fun i => 1 + variant.toNat + i)
  let valid := kind != 0
  let compatible :=
    if target == 1 || target == 5 then true
    else if target == 2 then valueCanInt kind || valueCanUint kind || kind == 14
    else if target == 3 then valueCanInt kind || valueCanUint kind || kind == 24 || (kind == 23 && element <= 2)
    else if target == 4 then kind == 24 || (kind == 23 && element == 1)
    else
      let elem := ((target - 6) / 2 + 1).toNat
      element == elem && (kind == 23 || kind == 17 && target % 2 == 0 && extent == 3)
  let minimum := if kind == 23 && target ≥ 6 then some extent.toNat else none
  let convert := valueCanConvert valid (target != 0) compatible minimum length
  let b := valueBool kind (variant % 2 == 1)
  let bytes := valueBytes kind (if element ≤ 2 then 8 else 2) addressable (variant == 0) values
  let byteText := report bytes (fun (nil, xs) => s!"{nil}:{String.intercalate "." (xs.map toString)}")
  return s!"{valueCanSet addressable ro}|{valueCanUint kind}|{valueCanInt kind}|{report (valueCanInterface valid ro) toString}|{report convert toString}|{report (valueAddr addressable ro) toString}|{report b toString}|{byteText}"
