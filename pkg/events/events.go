package events

var (
	SSA_1 = NewEvent(
		"ssa_1",
		"started listening",
		Low,
	)
	SSA_2 = NewEvent(
		"ssa_2",
		"received request for openapi spec as JSON",
		Low,
	)
	SSA_3 = NewEvent(
		"ssa_3",
		"failed to read openapi.json file",
		High,
	)
	SSA_4 = NewEvent(
		"ssa_4",
		"failed to write fileBytes to response",
		High,
	)
	SSA_5 = NewEvent(
		"ssa_5",
		"sent response with openapi spec as JSON",
		Low,
	)
	SSA_6 = NewEvent(
		"ssa_6",
		"received request for openapi spec as YAML",
		Low,
	)
	SSA_7 = NewEvent(
		"ssa_7",
		"failed to read openapi.yaml file",
		High,
	)
	SSA_8 = NewEvent(
		"ssa_8",
		"sent response with openapi spec as YAML",
		Low,
	)
	SSA_9 = NewEvent(
		"ssa_9",
		"server closed",
		High,
	)
	SSA_10 = NewEvent(
		"ssa_10",
		"request for financial claim source information received",
		Low,
	)
	SSA_11 = NewEvent(
		"ssa_11",
		"failed to decode request for financial claim source information",
		Medium,
	)
	// Deprecated: ssa_12 is no longer in use.
	SSA_12 = NewEvent(
		"ssa_12",
		"failed to read data file",
		High,
	)
	SSA_13 = NewEvent(
		"ssa_13",
		"sent response with financial claim source information",
		Low,
	)
	SSA_14 = NewEvent(
		"ssa_14",
		"failed to fetch financial claim source information from source system",
		High,
	)
)
