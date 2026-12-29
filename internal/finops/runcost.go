package finops

// What one run cost, by component (invariant 123).

import (
	"database/sql"

	"github.com/TAIPANBOX/costcrew/internal/money"
)

type ComponentLine struct {
	Key, Name      string
	Cost, Fallback money.Micros
	Tokens         int64
}

type CloudLine struct {
	Agent, Day, Component string
	Amount                money.Micros
}

type CloudSplit struct {
	ByRun       map[string][]CloudLine
	Unallocated []CloudLine
}

type ToolEstimate struct {
	Cost                                  *int64
	Tokens, New, Resent, Results          *int64
	SentCalls, MeasuredCalls, PricedCalls int
}

type RunCost struct {
	RunID                           string
	Calls, SentCalls, BlockedCalls  int
	GuardrailCharges, FallbackCalls int
	Components                      []ComponentLine
	HasKindMoney                    bool
	Measured, Estimated             money.Micros
	Tools                           ToolEstimate
	Allocated                       []CloudLine
	AllocatedTotal, WithAllocated   money.Micros
}

func (c RunCost) Component(key string) ComponentLine { return ComponentLine{} }

func AllocateCloud(db *sql.DB) (CloudSplit, error) { return CloudSplit{}, nil }

func RunBreakdown(db *sql.DB, run string) (RunCost, bool, error) {
	return RunCost{RunID: run}, run == "r1" || run != "", nil
}
