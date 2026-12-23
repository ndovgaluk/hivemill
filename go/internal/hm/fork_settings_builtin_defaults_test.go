package hm

import "time"

// The defaults of the built-in settings under the names of the constants they replaced (HM-174), for the older tests.
var (
	gateHookTimeout     = BuiltinDur(nil, biGateHookTimeoutS, time.Second)
	bossWakeMaxAttempts = BuiltinInt(nil, biBossWakeAttempts)
	bossWakeAck         = BuiltinDur(nil, biBossWakeAckS, time.Second)
	bossWakeGap         = BuiltinDur(nil, biBossWakeGapS, time.Second)
	stableFailAlert     = BuiltinInt(nil, biStableFailAlert)
	prDropGrace         = BuiltinDur(nil, biPRDropGraceMin, time.Minute)
	refreshSlotTTL      = BuiltinDur(nil, biRefreshSlotMin, time.Minute)
	baseRunBudget       = BuiltinDur(nil, biGateBaseBudgetS, time.Second)
	workGrace           = BuiltinDur(nil, biWorkGraceMin, time.Minute)
	conflictRoundsMax   = BuiltinInt(nil, biConflictRounds)
	// HM-175
	preflightFailTTL  = BuiltinDur(nil, biPreflightFailMin, time.Minute)
	FlowWaitWarnS     = int64(BuiltinInt(nil, biFlowWaitWarnS))
	FlowWaitBadS      = int64(BuiltinInt(nil, biFlowWaitBadS))
	obsStaleAfter     = BuiltinDur(nil, biObsStaleMin, time.Minute)
	changelogPage     = BuiltinInt(nil, biUIChangelogPage)
	boardShown        = BuiltinInt(nil, biUIBoardShown)
	maxNeeds          = BuiltinInt(nil, biUINeedsMax)
	chartMinDays      = BuiltinInt(nil, biUIChartMinDays)
	transcriptTurnCap = BuiltinInt(nil, biUITranscriptTurns)
	// HM-176
	machineUpdateTries = BuiltinInt(nil, biMachineUpdateTries)
	loadTTL            = BuiltinDur(nil, biLoadTTLS, time.Second)
	forkTsrMaxStreams  = int32(BuiltinInt(nil, biTsrMaxStreams))
	hubStale           = BuiltinDur(nil, biHubStaleS, time.Second)
	briefMax           = BuiltinInt(nil, biBossBriefMax)
)
