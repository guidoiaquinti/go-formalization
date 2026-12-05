import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.TypeWriterTypes

open GoLean.Go.Types.TypeWriterTypes
open GoLean.Go.Types.TypeWriters (Shape typeString)

private def intType : Shape := .basic "int"
private def hostShape : Shape := .named 0 "HNum"
private def dep : Shape := .named 1 "N"
private def aliasType : Shape := .named 1 "Alias"
private def words : List (Bool × Shape) := [(true,intType),(false,dep)]

private def ordinary (mode code : Nat) : TypeView :=
  match code with
  | 0 => .nilType
  | 1 => .ordinary intType
  | 2 => .unsafePointer
  | 3 => .ordinary hostShape
  | 4 => .ordinary aliasType
  | 5 => .ordinary (.pointer dep)
  | 6 => .ordinary (.slice aliasType)
  | 7 => .ordinary (.array 2 hostShape)
  | 8 => .ordinary (.channel 0 (.channel 2 dep))
  | 9 => .ordinary (.mapping (.basic "string") (.pointer dep))
  | 10 => .ordinary (.structure [("Field","\"a\"",aliasType)])
  | 11 => .tuple [("x",hostShape),("",dep)]
  | 12 => .ordinary (.signature [("x",dep)] [("",.basic "bool")] true)
  | 13 => .union words
  | 14 => .interfaceParts []
  | 15 => .interfaceParts ["comparable"]
  | _ => .interfaceParts ["A(x int) bool",typeWriterTyp mode (.union words)]

private def termCatalog : Array (Bool × String) :=
  #[(true,"int"),(false,"0probe/dep.N"),(true,"[]uint8"),(false,"float64"),(false,"string")]

def main : IO Unit := runTuple fun row => do
  match row with
  | [0,q,initial,shape] =>
    let pre := if initial == 0 then "" else "prior> "
    return pre ++ typeWriterTyp q.toNat (ordinary q.toNat shape.toNat)
  | 1 :: initial :: methodCount :: mode :: ids =>
    let pre := if initial == 0 then "" else "prior> "
    let methods := if methodCount == 0 then [] else if methodCount == 1 then ["A(int)#bool"]
      else ["A(int)#bool","Z()"]
    let terms := if mode == 0 || mode == 1 then Terms.universal
      else if mode == 2 then .empty else
        .finite (ids.map fun i => termCatalog[i.toNat]?.getD (false,""))
    let text := typeWriterTypeSet methods terms
    return pre ++ text ++ "|" ++ pre ++ typeWriterTyp 0 (.hashedInterface methods terms)
  | _ => throw (IO.userError "incomplete type/type-set profile")
