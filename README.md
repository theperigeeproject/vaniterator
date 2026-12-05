# Vaniterator

Offline vanity bech32 (`bc1q…`) address miner. Pure Go, no cgo, no network in the mining path. Private keys never leave the machine.

## Build

```sh
./build.sh
# or
go mod tidy && go build -o vaniterator .
```

## Usage

```sh
./run.sh --arglist dead,beef --out-echo
./run.sh --argfile words.txt --out-fs --bip39 --luckystrike
./run.sh --mine --out-fs --workers 8
```

Modes (exactly one): `--mine`, `--arglist a,b,c`, `--argfile path`.
Outputs (at least one): `--out-echo`, `--out-fs`.
Other: `--bip39`, `--gap N`, `--sequence N`, `--occurrence any|begin|end`, `--luckystrike`, `--workers N` (default `NumCPU-1`).

### `--sequence N`

Match N phrases concatenated directly one after another (repetition allowed),
instead of any single phrase. Default `1` = plain phrase matching.

```
--arglist sex,y --sequence 3   # matches "sexsexsex", "ysexsex", "sexsexy", ...
```

### `--occurrence`

Where the match must sit within the address:

- `any` (default) — substring anywhere.
- `begin` — starts at the first character (`bc1q`-prefixed vanity).
- `end` — ends at the final character.

## Recovering a key

```sh
./run.sh recover --mnemonic "guard mixture drift jewel chair west online field age unit plate foot" --index 7
# -> bc1q...:7:<wif>
```

Import the WIF into Electrum/Sparrow to get the exact key for that mnemonic+index.

## Output format

```
{address}:{priv};
```

Hex mode: `{address}:{hex};`
BIP39 mode: `{address}:{index}:{mnemonic};`

Results go to stdout only with `--out-echo`; all logs/progress go to stderr.

## File sink

Appends to `result.txt`, rotating to `result_{unix}.txt` at ~100 MB. Mutex-synchronized.

## Key derivation

- **Hex (default):** 32 random bytes → privkey → pubkey → P2WPKH bech32.
- **`--bip39`:** 128-bit entropy → 12-word mnemonic → PBKDF2 seed → `m/84'/0'/0'/0/{i}` for `i` in `[0, gap)`. PBKDF2 cost is amortized across `--gap` addresses per mnemonic, making bip39 mode far faster than one-address-per-mnemonic.

## Shutdown

SIGINT/SIGTERM → workers finish current attempt, sinks flush/close, exit 130.

## Validation round-trip

Take a `--bip39` result, run `recover --mnemonic <phrase> --index <idx>`, import the WIF into Sparrow/Electrum, confirm it resolves to the same address.
