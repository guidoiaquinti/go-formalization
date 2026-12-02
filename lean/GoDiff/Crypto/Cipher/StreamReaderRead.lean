import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Cipher.StreamReaderRead

open GoLean.Crypto.Cipher

def main : IO Unit := runTuple fun row => do
  let count :: mode :: raw := row | throw (IO.userError "expected read fixture")
  let backing ← raw.mapM (wordInput 8)
  let reply : ReadReply := if mode = 3 then .error (.callback 3) else
    .ok (count, if mode = 1 ∨ mode = 2 then some mode.toNat else none)
  let stream := fun (input : List (BitVec 8)) =>
    (if mode = 4 then .error (.callback 4) else .ok (), input.map (· ^^^ 0xa5))
  let (result, output, called) := streamReaderRead (reply, backing) stream
  let status := match result with
    | .error .bounds => "bounds"
    | .error (.callback token) => s!"panic:{token}"
    | .ok (n, none) => s!"{n}:nil"
    | .ok (n, some token) => s!"{n}:error{token}"
  return s!"{status}|{if called then 1 else 0}|" ++
    String.intercalate "," (output.map (fun b => toString b.toNat))
