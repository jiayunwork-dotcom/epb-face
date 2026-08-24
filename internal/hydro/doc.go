// Package hydro models the pore-water pressure acting on a shield tunnel
// excavation face.
//
// The water pressure is purely hydrostatic: when the phreatic surface
// stands above the excavation face, a water column of height h_w sits on
// the face and produces
//
//	u = gamma_w * h_w
//
// When the water table is at or below the excavation face there is no
// water column on the face and u is zero. The water table is described
// by its depth below the ground surface, which makes the comparison with
// the overburden (the face depth) direct.
//
// The unit weight of water gamma_w is supplied by the caller, typically
// 9.81 kN/m^3 for fresh water.
package hydro
