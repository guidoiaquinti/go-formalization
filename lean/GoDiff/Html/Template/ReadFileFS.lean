import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.ReadFileFS

def main : IO Unit := runTuple fun row => do
  let 0 :: file := row | throw (IO.userError "missing path marker")
  let (name, passedPath) := GoLean.Html.Template.readFileFS id (file.map Int.toNat)
  let render := fun data : List Nat => String.intercalate "," (data.map toString)
  return render name ++ "|" ++ render passedPath
