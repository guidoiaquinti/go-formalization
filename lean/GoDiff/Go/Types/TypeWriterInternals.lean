import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.TypeWriterInternals

open GoLean.Go.Types.TypeWriterInternals
open GoLean.Go.Types.TypeWriters (Shape)

def main : IO Unit := runTuple fun row => do
  let qual :: initial :: showMode :: layout :: typeMode :: constraints := row |
    throw (IO.userError "incomplete internal type writer profile")
  let mode := qual.toNat
  let pre := if initial == 0 then "" else "prior> "
  let names := showMode == 1
  let b := Shape.basic "int"
  let n := Shape.named 0 "N"
  let a := Shape.named 1 "Alias"
  let s := Shape.slice a
  let (params, results, variadic, types) := match layout with
    | 0 => ([],[],false,[])
    | 1 => ([("x",n)],[("",a)],false,[b,n,a])
    | 2 => ([("",b),("opts",a)],[("result",s)],true,[a,s])
    | _ => ([("x",b),("y",s)],[("",n),("ok",.basic "bool")],false,[s,n,b])
  let tparams := constraints.zipIdx.map fun (bound,i) =>
    ((#["T","U","V"])[i]?.getD "",bound.toNat)
  let named := match typeMode with
    | 0 => typeWriterTypeName mode none "int"
    | 1 => typeWriterTypeName mode (some 0) "N"
    | _ => typeWriterTypeName mode (some 1) "Alias"
  return String.intercalate "|" ([
    typeWriterSignature mode names tparams params results variadic,
    typeWriterTuple mode names variadic params,
    named, typeWriterTypeList mode types, typeWriterTParamList tparams].map (pre ++ ·))
