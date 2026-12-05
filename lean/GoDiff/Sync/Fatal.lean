import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Sync.Fatal

private def render (result : GoLean.Sync.FatalResult) : String :=
  String.intercalate " " (toString result.exitStatus :: toString result.unwinds ::
    result.diagnostic.map toString)

def main : IO Unit := runTuple fun row => do
  let _ :: message := row | throw (IO.userError "expected case marker")
  let bytes := message.map Int.toNat
  let thrown := GoLean.Sync.throw bytes
  let internalThrown := GoLean.Internal.Sync.throw bytes
  return String.intercalate " | " [
    render (GoLean.Sync.fatal bytes),
    s!"{render thrown.termination} {thrown.runtimeFrames}",
    render (GoLean.Internal.Sync.fatal bytes),
    s!"{render internalThrown.termination} {internalThrown.runtimeFrames}"]
