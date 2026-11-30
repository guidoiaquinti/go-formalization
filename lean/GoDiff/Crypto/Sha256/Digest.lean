import GoLean.Crypto.Sha256.Public
import GoDiff.Math.Bits.Tuple

open GoLean.Crypto.Internal.Fips140.Sha256
open GoLean.Crypto.Sha256 (newHash sum224 sum256 register)

private def render (data : Bytes) : String :=
  String.ofList (data.flatMap fun b =>
    let digit := fun n => if n < 10 then Char.ofNat (48+n) else Char.ofNat (87+n)
    [digit (b.toNat/16),digit (b.toNat%16)])

private def describe (d : Digest) : String :=
  let words := String.intercalate "," (d.words.toList.map toString)
  s!"{words}/{d.buffered}/{d.length}/{render d.buffer}"

private def digest (variant : Int) : Digest :=
  if variant == 224 then new224 else new256

def main : IO Unit := runTuple fun row => do
  let op :: variant :: parameter :: raw := row | throw (IO.userError "expected digest fixture")
  let bytes ← raw.mapM (wordInput 8)
  let initial := digest variant
  match op with
  | 0 =>
    let pre := [0x4a,0,0x7f]
    let first := write initial (bytes.take parameter.toNat)
    let d := write first (bytes.drop parameter.toNat)
    let cloned := write (clone d) [0xd3]
    let (done,computed) := checkSum d
    let result := (sum d pre).map render |>.getD "panic"
    let calculated := computed.map render |>.getD "panic"
    return String.intercalate "|" [
      describe initial,toString (size d),toString (blockSize none),
      toString bytes.length,describe first,describe d,
      render (marshalBinary d),render (appendBinary d pre),
      result,describe done,calculated,describe cloned,describe (reset d)]
  | 1 =>
    match unmarshalBinary initial bytes with
    | .ok d => return "ok|" ++ describe d ++ "|" ++ render (marshalBinary d)
    | .error .identifier => return "identifier|" ++ describe initial
    | .error .size => return "size|" ++ describe initial
  | 2 =>
    let input ← match unmarshalBinary initial (bytes.take 108) with
      | .ok d => pure d
      | .error _ => throw (IO.userError "invalid initial block state")
    return describe (blockGeneric input (bytes.drop 108))
  | 3 =>
    let small := (consumeUint32 bytes).map (fun (tail,n) => s!"{n}:{render tail}") |>.getD "panic"
    let large := (consumeUint64 bytes).map (fun (tail,n) => s!"{n}:{render tail}") |>.getD "panic"
    return small ++ "|" ++ large
  | 4 =>
    let newDigest := if variant == 224 then GoLean.Crypto.Sha256.new224 else newHash
    let sumBulk := if variant == 224 then sum224 bytes else sum256 bytes
    let registered := register (fun _ => none) (if variant == 224 then 4 else 5)
    let hashFrom := fun d => (sum (write d bytes) []).map render |>.getD "panic"
    return String.intercalate "|" [
      toString (size newDigest), toString (blockSize (some newDigest)),
      render (marshalBinary newDigest),sumBulk.map render |>.getD "panic",
      hashFrom newDigest,registered.map hashFrom |>.getD "missing"]
  | _ => throw (IO.userError "unknown SHA-2 fixture")
