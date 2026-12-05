import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.ValueSequence

open GoLean.Reflect

private def result (r : Except String α) (render : α → String) : String :=
  match r with
  | .error msg => "!" ++ msg
  | .ok x => render x

private def elem (e : SequenceElement) : String :=
  s!"{e.byte}:{e.addressable}:{e.writable}:{e.exported}:{e.definedByte}"

private def view (v : SequenceWindow) : String :=
  let bytes := String.intercalate "." (v.data.map toString)
  s!"{v.length}:{v.capacity}:{v.addressable}:{v.writable}:{v.exported}:{v.nil}:{v.identity}:{bytes}"

def main : IO Unit := runTuple fun row => do
  let kind :: length :: cap :: route :: nil :: ptr :: named :: i :: j :: k :: bytes := row
    | throw (IO.userError "expected Value sequence profile")
  let v : SequenceValue := ⟨kind.toNat,length.toNat,cap.toNat,bytes.map Int.toNat,
    route != 0 && kind != 0,route == 2 && kind != 0,nil == 1,ptr == 1,named == 1⟩
  return s!"{result (valueLen v) toString}|{result (valueCap v) toString}|{result (valueIndex v i) elem}|{result (valueSlice v i j) view}|{result (valueSlice3 v i j k) view}"
