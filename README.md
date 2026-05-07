# beauforta

Beauforta is an offline Go CLI that translates wind forecasts and on-site observations into conservative beach, lake, kayaking, canoeing, paddleboarding, swimming/float, and exposed-walk go / modify / no-go cards.

It uses deterministic rules only: Beaufort scale bands, visible water/land indicators (ripples, wavelets, whitecaps, spray, blowing sand, flags, trees), fetch, gust margin, offshore/onshore/crosswind direction, and route-return risk.

## Install

From a checkout:

```bash
git clone https://github.com/mojomast/beaufortaussy.git
cd beaufortaussy
go build -o beauforta .
```

Or with Go installed:

```bash
go install github.com/mojomast/beaufortaussy@latest
```

## Usage

Show help:

```bash
beauforta --help
beauforta assess --help
```

Convert a speed to a Beaufort band:

```bash
beauforta beaufort --speed 14 --unit mph
beauforta beaufort --speed 12 --unit knots --json
```

Assess a novice kayak outing:

```bash
beauforta assess \
  --activity kayak \
  --skill novice \
  --wind 10 --gust 18 --unit mph \
  --wind-dir W --route-out E --shore-to-water E \
  --fetch medium \
  --obs wavelets,snapping_flags
```

Assess a paddleboard case with printable decision card:

```bash
beauforta card \
  --activity paddleboard --skill novice \
  --wind 14 --gust 22 --fetch long \
  --obs whitecaps \
  --wind-dir W --route-out E --shore-to-water E
```

Emit JSON for scripts:

```bash
beauforta assess --activity beach --wind 18 --obs blowing_sand --children --json
```

Print built-in examples:

```bash
beauforta sample
```

## Direction flags

- `--wind-dir`: direction the wind comes **from** (`N`, `SW`, `270`, etc.).
- `--route-out`: planned outbound route direction.
- `--shore-to-water`: direction from shore toward open water. If the wind is blowing this way, Beauforta treats it as offshore drift risk.

Example: wind from west (`W`) blows east. If open water is east of shore (`--shore-to-water E`), that is offshore.

## Safety disclaimer

Beauforta is a conservative educational aid, not a marine forecast, rescue service, lifeguard, instructor, or local authority. Obey official warnings, rescue flags, closures, thunder/lightning rules, rental limits, cold-water guidance, and flotation/PFD requirements. If conditions or group ability are uncertain, do not launch; choose a sheltered or indoor alternative.

## Test

```bash
go test ./...
```

Build verification used by the tournament slot:

```bash
export PATH="$HOME/.local/go-toolchain/go/bin:$HOME/go/bin:$PATH"
go mod tidy
go test ./...
go build -o beauforta .
```
