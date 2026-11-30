import GoLean.Math.Big.LegacyRandCooked

namespace GoLean.Math.Big.LegacyRand

structure State where
  tap : Nat
  feed : Nat
  values : Array UInt64
deriving Inhabited

private def seedStep (x : Nat) : Nat :=
  48271 * x % 2147483647

def seed (value : Int) : State :=
  let reduced := (value % 2147483647).toNat
  let initial := if reduced == 0 then 89482311 else reduced
  let warmed := (List.range 20).foldl (fun x _ => seedStep x) initial
  let (_, values) := LegacyRandCooked.words.foldl (fun (prev, vec) cooked =>
    let first := seedStep prev
    let second := seedStep first
    let third := seedStep second
    let word := (UInt64.ofNat first <<< 40) ^^^ (UInt64.ofNat second <<< 20) ^^^
      UInt64.ofNat third ^^^ cooked
    (third, vec.push word)) (warmed, (#[] : Array UInt64))
  ⟨0, 334, values⟩

def nextUint32 (state : State) : Nat × State :=
  let tap := (state.tap + 606) % 607
  let feed := (state.feed + 606) % 607
  let word := state.values[tap]! + state.values[feed]!
  (((word >>> 31).toNat % 2 ^ 32), ⟨tap, feed, state.values.set! feed word⟩)

end GoLean.Math.Big.LegacyRand
