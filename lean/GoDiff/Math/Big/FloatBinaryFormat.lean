import GoLean.Math.Big.FloatBinaryFormat
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.FloatState (State)
open GoLean.Math.Big.FloatBinaryFormat

private def wire (bytes : List UInt8) : String :=
  String.intercalate "," (bytes.map (fun b => toString b.toNat))

def main : IO Unit := runTuple fun row => do
  let kind :: sign :: sig :: exp :: inputPrec :: mode :: outPrec :: initial := row |
    throw (IO.userError "expected Float format fixture")
  let magnitude := match kind with
    | 0 => .zero
    | 1 => .finite sig.toNat exp
    | _ => .infinity
  let x : State := ⟨magnitude,sign != 0,inputPrec.toNat,mode.toNat,0⟩
  let initial := initial.map (UInt8.ofNat ∘ Int.toNat)
  let direct := if kind == 2 then ["-","-","-"]
    else [fmtB x,fmtP x,fmtX x outPrec].map (fun s => wire (initial ++ s.toUTF8.data.toList))
  let formats : List Format := [.binary,.fractionHex,.hex]
  return String.intercalate "|" (direct ++
    formats.flatMap (fun f => [wire (append initial x f outPrec),wire (text x f outPrec)]))
