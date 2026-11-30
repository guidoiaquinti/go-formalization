import GoLean.Go.Types.AliasResolution
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.AliasResolution

private def terminal : Nat → Link
  | 1 => .basic 1
  | 2 => .named 2
  | 3 => .typedNilAlias
  | 4 => .typedNilNamed
  | _ => .nilType

private def cacheId (c : Option Link) := (c.map Link.identity).getD 0

def main : IO Unit := runTuple fun row => do
  let [terminalId, depth, nestedCache, rootCache, prelinked, nonalias] := row |
    throw (IO.userError "invalid alias fixture")
  let resolved := terminal terminalId.toNat
  let nested := (List.range depth.toNat).foldl (fun link i =>
    .alias (20+i) link (if nestedCache == 0 then none else some (.basic 9))) resolved
  let actual := if rootCache == 0 then none else some (terminal rootCache.toNat)
  let created := newAlias 1 10 nested (if prelinked == 0 then none else some 9)
  let root := if nonalias == 0 then Link.alias 10 nested actual else resolved
  let (publicResult, publicCache) := unalias root
  let (privateResult, privateCache) := resolveAlias nested actual
  let nestedId := created.rhs.identity
  return s!"{created.object}|{created.origin}|{nestedId}|{cacheId created.actual}|{created.linkedType}|{publicResult.identity}|{cacheId publicCache}|{privateResult.identity}|{cacheId privateCache}|{cacheId (cleanup nested actual)}|{(asNamed root).getD 0}"
