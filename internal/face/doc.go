// Package face assembles the recommended support pressure for a shield
// tunnel excavation face from the Rankine soil model (internal/soil) and
// the hydrostatic water model (internal/hydro).
//
// A face needs a support pressure between two bounds:
//
//   - the lower bound keeps the face from collapsing inward. It is the
//     active pressure sigma_a, floored at zero (a self-supporting soil),
//     plus the pore-water pressure u and a safety margin;
//   - the upper bound keeps the face from blowing outward. It is the
//     passive pressure sigma_p plus u and the same safety margin.
//
// The package also implements the cross-rule checks that must always
// hold for the model: doubling only the cover of a cohesionless soil
// doubles the active pressure, raising only the friction angle lowers
// the active pressure, and moving the water table from below the face to
// above it raises every pressure line by exactly gamma_w * h_w.
package face
