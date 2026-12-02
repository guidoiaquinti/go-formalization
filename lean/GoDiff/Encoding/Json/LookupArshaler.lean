import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.LookupArshaler

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [kind, mode] := row | throw (IO.userError "expected arshaler kind and cache mode")
  let cached := if mode == 1 then some "sentinel" else none
  let standard := if kind == 2 then "7|false" else "true|false"
  let injectMethods := fun value => if kind == 1 then "\"method\"|true" else value
  let injectTime := fun value => if kind == 2 then "duration-error|true" else value
  let concurrent := if mode == 2 then some (injectTime (injectMethods standard)) else none
  let (result, stored) := lookupArshaler cached standard injectMethods injectTime concurrent
  return result ++ if stored == some result then "|cached" else "|different"
