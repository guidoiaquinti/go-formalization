import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerTermination

open GoLean.Go.Types.CheckerTermination

private def flag (value : Int) : Bool := value == 1

private def readStmt (fuel : Nat) (input : List Int) : Option (Statement × List Int) :=
  match fuel, input with
  | 0, _ => none
  | f + 1, row => do
    let list (count : Nat) (start : List Int) : Option (List Statement × List Int) := do
      let mut rest := start
      let mut statements := []
      for _ in [:count] do
        let (s, tail) ← readStmt f rest
        rest := tail
        statements := s :: statements
      return (statements.reverse, rest)
    match row with
    | 0 :: rest => some (.ordinary, rest)
    | 1 :: rest => some (.empty, rest)
    | 2 :: panic :: rest => some (.call (flag panic), rest)
    | 3 :: rest => some (.returnStmt, rest)
    | 4 :: rest => some (.goto, rest)
    | 5 :: rest => some (.fallthrough, rest)
    | 6 :: name :: rest => some (.breakStmt (if name < 0 then none else some name.toNat), rest)
    | 7 :: name :: rest =>
      let (s, tail) ← readStmt f rest
      return (.labeled name.toNat s, tail)
    | 8 :: count :: rest =>
      let (ss, tail) ← list count.toNat rest
      return (.block ss, tail)
    | 9 :: hasAlt :: rest =>
      let (body, afterBody) ← readStmt f rest
      if flag hasAlt then
        let (alt, tail) ← readStmt f afterBody
        return (.conditional body (some alt), tail)
      else return (.conditional body none, afterBody)
    | 10 :: condition :: rest =>
      let (s, tail) ← readStmt f rest
      return (.loop (flag condition) s, tail)
    | 11 :: rest =>
      let (s, tail) ← readStmt f rest
      return (.rangeLoop s, tail)
    | 12 :: count :: rest =>
      let mut tail := rest
      let mut clauses := []
      for _ in [:count.toNat] do
        let defaultCase :: rest := tail | failure
        let (s, afterCase) ← readStmt f rest
        clauses := (flag defaultCase, s) :: clauses
        tail := afterCase
      return (.switchStmt clauses.reverse, tail)
    | 13 :: count :: rest =>
      let (arms, tail) ← list count.toNat rest
      return (.selectStmt arms, tail)
    | _ => none

def main : IO Unit := runTuple fun row => do
  let some (s, []) := readStmt row.length row | throw (IO.userError "incomplete statement tree")
  return toString (checkerIsTerminating (row.length + 8) s)
