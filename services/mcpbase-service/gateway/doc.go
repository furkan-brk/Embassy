// Package gateway is the HTTP edge of an Embassy node: everything the web
// panel talks to. Requests pass the edge (edge.go, ratelimit.go), sign-in
// (auth.go) and the role matrix (rbac.go); then a routes_*.go file calls one
// of the interfaces in ports.go. The gateway holds no business rules of its
// own.
//
// It covers EPIC 3 (EmbassyAPIGateway) of the design document, F-GW-01 to F-GW-10.
package gateway
