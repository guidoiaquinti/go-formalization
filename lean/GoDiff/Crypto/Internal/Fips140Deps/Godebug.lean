import GoLean.Crypto.Internal.Fips140Deps.Godebug
import GoDiff.Math.Bits.Tuple

open GoLean.Crypto.Internal.Fips140Deps.Godebug

private def encode (s : String) : String :=
  String.intercalate "," (s.toUTF8.data.toList.map (fun b => toString b.toNat))

private def showResult : Except String String → String
  | .ok text => encode text
  | .error issue => "panic:" ++ encode issue

def main : IO Unit := runTuple fun row => do
  let known :: nameSize :: firstSize :: raw := row | throw (IO.userError "expected GODEBUG row")
  let bytes ← raw.mapM fun b => UInt8.ofNat <$> pure b.toNat
  let stringOf (xs : List UInt8) := String.fromUTF8! ⟨xs.toArray⟩
  let name := stringOf (bytes.take nameSize.toNat)
  let args := bytes.drop nameSize.toNat
  let first := stringOf (args.take firstSize.toNat)
  let second := stringOf (args.drop firstSize.toNat)
  let documented := known == 1
  let init := new name
  let (used, original) := settingValue init documented first
  let direct := value name documented first
  let (_, repeated) := settingValue used documented first
  let (_, current) := settingValue used documented second
  let newCurrent := value name documented second
  return String.intercalate "|" ([encode init.input] ++ [original,direct,repeated,current,newCurrent].map showResult)
