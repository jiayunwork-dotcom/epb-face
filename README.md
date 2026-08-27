# epb-face

`epb-face` is a command-line calculator for the support pressure of a shield
tunnel excavation face. You give it the overburden thickness, the soil unit
weight, cohesion and friction angle, the excavation diameter, the ground-water
position and a safety margin; it reports the Rankine active earth pressure,
the pore-water pressure acting on the face, and a recommended support-pressure
range.

The kernel is Rankine earth-pressure theory plus a simple hydrostatic water
model:

    K_a = tan^2(45 - phi/2)
    sigma_a = K_a * gamma * z - 2 * c * sqrt(K_a)
    u = gamma_w * h_w

`sigma_a` is the smallest support pressure that keeps the face from collapsing
inward. The passive pressure `sigma_p = K_p * gamma * z + 2 * c * sqrt(K_p)`
bounds it from above: exceeding it blows the face outward. The recommended
range is `[sigma_a + u + margin, sigma_p + u + margin]`, with `sigma_a` floored
at zero when the soil is self-supporting.

Vertical stress in a silo of width equal to the excavation diameter follows
Terzaghi arching and stays below the geostatic `γz`; a surface surcharge
decays with depth. Face volume-loss ratio is 1 at active balance and falls
as support pressure rises toward the passive bound.

## Usage

Build the binary:

    go build -o epb-face .

Run the bundled clay case:

    ./epb-face pressure example/clay-12m.json

The output lists `Ka`, `sigma_a`, the water pressure `u` and the recommended
range:

    case               clay-12m
    Ka                 0.4903
    Kp                 2.0396
    active sigma_a     80.84 kPa
    passive sigma_p    509.92 kPa
    water u            29.43 kPa
    safety margin      20.00 kPa
    recommended range  130.27 .. 559.35 kPa

Machine-readable output is available with `-json`:

    ./epb-face pressure -json example/clay-12m.json

The `cross` subcommand re-checks the model invariants that always hold for
this kernel, for example that doubling only the overburden of a cohesionless
soil doubles the active pressure, and that raising only the friction angle
lowers the active pressure:

    ./epb-face cross example/clay-12m.json

The `sweep` subcommand prints response tables for the overburden, the friction
angle and the water head:

    ./epb-face sweep example/clay-12m.json

## Input document

The `pressure` subcommand reads a JSON document. All lengths are in metres,
pressures in kPa and unit weights in kN/m^3. Field names are lowercase words
separated by underscores:

| field | meaning |
|-------|---------|
| `name` | label for the report |
| `overburden_m` | cover thickness above the face |
| `diameter_m` | excavation diameter |
| `unit_weight_kpa_per_m` | soil unit weight |
| `cohesion_kpa` | drained cohesion |
| `phi_deg` | drained friction angle, degrees |
| `water_present` | whether a phreatic surface exists |
| `water_table_depth_m` | depth of the water table below ground |
| `water_unit_weight_kpa_per_m` | water unit weight |
| `margin_kpa` | safety margin added to both bounds |

When the water table sits at or below the excavation face, `u` is zero; when
it rises above the face, `u = gamma_w * h_w` appears and shifts the whole
recommended range upward. A cohesionless soil makes the active pressure scale
linearly with the cover, so doubling the cover doubles `sigma_a`.

## Failure modes

The tool fails loudly instead of printing silent wrong numbers:

- Zero or negative overburden, zero or negative unit weight, a friction angle
  outside 0..45 degrees, or a zero or negative diameter are rejected.
- A non-positive water unit weight with water present is rejected.
- A negative safety margin is rejected.
- Unknown JSON fields, malformed documents and missing files are reported with
  the offending context.

All errors go to stderr and the process exits non-zero.

## Building and testing

    go build ./...
    go test ./...

The Rankine kernel, the water model and the support-pressure assembly live
under `internal/`; `main.go` only wires the command line.

## License

See LICENSE.
