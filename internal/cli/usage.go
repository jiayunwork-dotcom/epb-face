package cli

func Version() string {
	return "epb-face 1.0.0"
}

func Usage() string {
	return `epb-face - shield tunnel face support pressure calculator

usage: epb-face <subcommand> [args]

subcommands:
  pressure <case.json> [-json]
      evaluate the Rankine active pressure, the pore-water pressure and
      the recommended support range for a case document
  cross <case.json>
      verify the cross-rule invariants of the model for a case document
  sweep <case.json>
      print response tables for the overburden, the friction angle and
      the water head
  serve [addr]
      start the HTTP API (default :8080)
  version
      print the version banner
  help
      show this help

examples:
  epb-face pressure example/clay-12m.json
  epb-face pressure -json example/clay-12m.json
  epb-face cross example/clay-12m.json
  epb-face sweep example/clay-12m.json
`
}
