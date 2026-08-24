// Package soil implements Rankine active and passive earth pressure for a
// homogeneous cohesive-frictional soil stratum.
//
// The face of an earth pressure balance (EPB) shield is held against the
// ground by a pressurised support medium. The two classical bounds on that
// support pressure come from Rankine's theory:
//
//   - the active pressure
//     sigma_a = K_a*gamma*z - 2*c*sqrt(K_a)
//     is the smallest support pressure that keeps the face from collapsing
//     inward, and
//   - the passive pressure
//     sigma_p = K_p*gamma*z + 2*c*sqrt(K_p)
//     is the largest support pressure the ground can take before the face
//     is pushed outward (a blow-out).
//
// The pressure coefficients follow from the friction angle phi:
//
//	K_a = tan^2(45 - phi/2)
//	K_p = tan^2(45 + phi/2)
//
// This package only reasons about soil. The pore-water model lives in
// internal/hydro and the assembly of the recommended support range lives
// in internal/face.
package soil
