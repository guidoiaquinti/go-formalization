import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.ParseGlob

open GoLean.Html.Template

def main : IO Unit := runTuple fun row => do
  let [entry, receiver, patternCode] := row | throw (IO.userError "expected entry point, receiver and pattern")
  let check (r : Int) : Except Nat Unit := if r == 2 then .error 1 else .ok ()
  let pattern := (#["[", "missing*", "a", "[ab]", "bad", "sub"] : Array String)[patternCode.toNat]!
  let glob : String → Except Nat (List String)
    | "[" => .error 2
    | "missing*" => .ok []
    | "[ab]" => .ok ["a", "b"]
    | name => .ok [name]
  let noMatches (p : String) := if p == "missing*" then 3 else 6
  let parse : List String → Except Nat String
    | ["bad"] => .error 4
    | ["sub"] => .error 5
    | names => .ok (String.intercalate "," names)
  let result := if entry == 0 then parseGlob (check receiver) glob noMatches parse pattern
    else if entry == 1 then templateParseGlob receiver check glob noMatches (fun _ => parse) pattern
    else packageParseGlob glob noMatches
      (fun (root : Option Int) names => if root.isNone then parse names else .error 7) pattern
  match result with
  | .error code => return toString code
  | .ok names => return s!"0 {names}"
