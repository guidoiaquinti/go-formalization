import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.TreeCopyBackup

open GoLean.Text.Template.Parse

private def bytes (input : List Int) : IO (List Nat × List Int) := do
  let size :: tail := input | throw (IO.userError "expected byte count")
  return ((tail.take size.toNat).map Int.toNat, tail.drop size.toNat)

private def byteWire (bytes : List Nat) : String := String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let present :: rootTag :: peek :: size :: rest := row | throw (IO.userError "expected tree profile")
  let (name, rest) ← bytes rest
  let (parseName, rest) ← bytes rest
  let (text, rest) ← bytes rest
  let (leftDelim, rest) ← bytes rest
  let (rightDelim, _) ← bytes rest
  let hasRoot := if rootTag == 0 then none else some rootTag.toNat
  let state : ParseTreeState := {
    parseName := parseName, root := hasRoot, mode := 3, text := text, lexer := some 1,
    tokens := [⟨1, 2, [120], 3⟩, ⟨4, 5, [121], 6⟩, ⟨7, 8, [122], 9⟩],
    peekCount := peek.toNat, vars := some [1], treeSet := some 1,
    actionLine := 1, rangeDepth := 2, stackDepth := 3, leftDelim := leftDelim, rightDelim := rightDelim
  }
  let tree := if present == 0 then none
    else some (⟨name, some ⟨[1], 1, some 1⟩, state, 0⟩ : NewParseTree)
  let copyRoot : CopyRoot := fun tag => if tag == 3 then .error () else .ok (tag + 8)
  let copied := (parseTreeCopy tree copyRoot).toOption.elim "panic" fun result =>
    result.elim "nil" fun new =>
      let kept := new.state
      let zeroed := new.funcs.isNone && kept.mode == 0 && kept.lexer.isNone && kept.tokens.length == 3 &&
        kept.tokens.all (fun token => token.kind == 0 && token.pos == 0 && token.line == 0 && token.value.isEmpty) &&
        kept.peekCount == 0 && kept.vars.isNone && kept.treeSet.isNone &&
        kept.actionLine == 0 && kept.rangeDepth == 0 && kept.stackDepth == 0
      String.intercalate "|" [byteWire new.name, byteWire kept.parseName, byteWire kept.text,
        byteWire kept.leftDelim, byteWire kept.rightDelim, toString (kept.root.getD 0),
        toString (new.identity != 0), toString zeroed]
  let backup := tree.map fun value => (⟨BitVec.ofInt size.toNat peek, value.identity⟩ : TreeBackupState size.toNat Nat)
  let backedUp := (parseTreeBackup backup).elim "panic" (fun result =>
    s!"{result.peekCount.toInt},{result.untouched == 0}")
  return copied ++ "~" ++ backedUp
