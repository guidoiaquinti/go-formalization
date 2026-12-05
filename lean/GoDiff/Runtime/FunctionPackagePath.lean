import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.FunctionPackagePath

open GoLean.Runtime.FunctionPackagePath

def main : IO Unit := runTuple fun row => do
  let _ :: name := row | throw (IO.userError "incomplete function package profile")
  return match funcpkgpath (name.map Int.toNat) with
  | none => "fatal bounds failure"
  | some path => "path:" ++ String.intercalate "," (path.map toString)
