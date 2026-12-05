import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.TreeLifecycle

open GoLean.Text.Template.Parse

private def decodeMap (code : Nat) : Option LifecycleFuncMap :=
  if code == 0 then none
  else some ⟨(code - 1) / 4 >= 2, (code - 1) % 4 >= 2⟩

private def resultWire (panicked : Bool) (tree : Option LifecycleTree) : String :=
  let status := if panicked then "panic" else "ok"
  let fields := tree.elim "nil" fun new =>
    let options := new.lexer.elim "nil" fun lexer =>
      s!"{lexer.identity},{lexer.options.emitComment},{lexer.options.breakOK},{lexer.options.continueOK}"
    let vars := new.vars.elim "nil" fun vars =>
      String.intercalate ";" (vars.map fun bytes => String.intercalate "," (bytes.map toString))
    s!"{new.root.isSome},{new.mode},{options},{vars},{new.funcs.isSome},{new.funcs.map LifecycleFunctions.capacity |>.getD 0},{new.treeSet.getD 0},{new.stackDepth},{new.untouched == 1}"
  status ++ "|" ++ fields

def main : IO Unit := runTuple fun row => do
  let present :: mode :: lexerMode :: treeSet :: stack :: withFuncs :: capacity :: maps := row
    | throw (IO.userError "expected parser lifecycle profile")
  let oldLexer : LifecycleLexer := ⟨1, ⟨true, true, true⟩, 1⟩
  let oldFuncs : LifecycleFunctions := ⟨[none], 1⟩
  let tree := if present == 0 then none
    else some (⟨some 1, mode.toNat, some oldLexer, some [[111, 108, 100]], some oldFuncs, some 1, stack, 1⟩ : LifecycleTree)
  let lexer := if lexerMode == 0 then none
    else if lexerMode == 1 then some oldLexer else some ⟨2, ⟨false, false, false⟩, 1⟩
  let funcs := if withFuncs == 0 then none else some ⟨maps.map (decodeMap ∘ Int.toNat), capacity.toNat⟩
  let target := if treeSet == 0 then none else some treeSet.toNat
  let (panicked, started) := parseTreeStartParse tree funcs lexer target
  let stopped := parseTreeStopParse tree
  return resultWire panicked started ++ "~" ++ resultWire stopped.isNone stopped
