import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.Instantiate

open GoLean.Go.Types.Instantiate

def main : IO Unit := runTuple fun row => do
  let kind :: arity :: validate :: args := row | throw (IO.userError "expected instantiation profile")
  let arguments := args.map Int.toNat
  let sat := arguments.zipIdx |>.map fun (arg, index) => arg == index
  return match instantiate kind.toNat arity.toNat arguments (validate == 1) sat with
  | .badOrigin => "bad origin"
  | .emptyArguments => "empty"
  | .notGeneric => "not generic"
  | .wrongCount => "wrong count"
  | .invalidArgument index => s!"argument {index}"
  | .wrongCountPanic => "count panic"
  | .instanceOf form values => s!"instance {form} {String.intercalate "," (values.map toString)}"
