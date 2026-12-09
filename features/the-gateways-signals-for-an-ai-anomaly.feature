# language: en

Feature: An AI-desk anomaly's triage carries the gateway's own signals

  Asked for in the plan of 2026-12-09 for the agent runs through AWS and
  Bedrock (the J6 scenario): when the AI desk's spend jumps, the console says
  within seconds which agent and why, telling a runaway agent from a change of
  price, a misconfiguration and a stolen key (the same key from a new source),
  where the cloud's budgets react hours later. The triage packet carries the
  evidence, and typryx's triage.anomaly_class reads it as counts.

  # @test:TestARunawayAgentIsAboveItsOwnBaselineAtTheSamePrice
  Scenario: A runaway agent is far above its own days at the same price
    Given 28 ordinary days of an agent and a day on which it made twenty times its calls
    When the signals are read for the day's anomaly
    Then the agent is named as far above its own baseline
    And no change of price, new model or key from a new source is reported

  # @test:TestAnAgentJustUnderThreeTimesItsBaselineIsNotFlagged
  Scenario: Three times an agent's average day is the threshold
    Given an agent with ten calls a day
    When it makes 29 calls on the day, and then 30
    Then 29 is not flagged and 30 is

  # @test:TestAChangeOfPriceIsFlatVolumeAtAnotherUnitPrice
  Scenario: A change of price is flat volume at another unit price
    Given the same calls on the day at twice the cost per token
    When the signals are read
    Then the model's unit price per million tokens is reported against its baseline, with the move in basis points
    And no agent is reported as running away

  # @test:TestAPriceMoveUnderTenPercentIsNotFlagged
  Scenario: Ten percent is the threshold of a price move
    Given a model's unit price 9 percent above its baseline, and then 10 percent
    When the signals are read
    Then 9 percent is not a change of price and 10 percent is

  # @test:TestAMisconfigurationIsANewModelOrFarMoreTokensPerCall
  Scenario: A misconfiguration shows as a new model or far more tokens per call
    Given calls on the day to a model nobody called in the 28 days before, with far longer prompts
    When the signals are read
    Then the model is named as new on the day and the tokens per call are set against the baseline's

  # @test:TestAKeyUsedFromANewSourceIsNamed
  Scenario: A known key used from a new source is named
    Given a key used for 28 days by one agent through one door
    When another agent uses it through another door on the day, with the gateway's identity findings
    Then the key, the agent, the door and the calls are named as a new source
    And the identity findings are counted

  # @test:TestTheKeysOwnAgentThroughANewDoorIsANewSource
  Scenario: The key's own agent through a door it never used is a new source
    Given a key always used through the Bedrock door
    When the same agent uses it through the main door
    Then that is a new source

  # @test:TestAKeyNeverSeenBeforeIsNotAKeyFromANewSource
  Scenario: A key with no history is new, not a known key from a new source
    Given a key the 28 days before never saw
    When it is used on the day
    Then it is named as a key new on the day and not as a known key from a new source

  # @test:TestSignalsReadOnlyTheAnomalysTeamAndServiceAndLeaveBlockedCallsOut
  Scenario: The signals read only the anomaly's own series
    Given calls of another team on the same day and calls the gateway blocked
    When the signals are read
    Then only the anomaly's team's calls are counted, and the blocked calls are counted apart

  # @test:TestNoGatewayRowsIsNoSignals
  Scenario: No gateway calls, or a cloud anomaly, gives no signals
    Given a store with no gateway calls, or an anomaly on a cloud desk
    When the signals are read
    Then there are none

  # @test:TestTheSummaryCountsAndNamesNobody
  Scenario: The summary counts and names nobody
    Given a runaway agent and a key used from a new source
    When the summary is written
    Then it counts the calls, the agents and the keys and names no agent, key, team, model or door

  # @test:TestAnAIAnomalysPacketCarriesTheGatewaysSignals
  Scenario: The triage packet carries the signals and how to read them
    Given an AI-desk anomaly with the gateway's calls behind it
    When the analyst's packet is built
    Then it carries the signals after the anomaly, the agents and the key named, and how each cause reads

  # @test:TestUnderAggregatesTheSignalsAreCountsAlone
  Scenario: Under aggregates the signals are counts alone
    Given the installation sends aggregates
    When the packet is built
    Then the signals are counts and no agent or key is named

  # @test:TestACloudAnomalysPacketCarriesNoGatewaySignals
  Scenario: A cloud anomaly's packet carries no gateway signals
    Given an anomaly on a cloud desk
    When the packet is built
    Then it carries no gateway signals

  # @test:TestAnAIAnomalysLineCarriesTheSignalCountsAndNoNames
  Scenario: typryx reads the signals as counts in the anomaly field
    Given an AI-desk anomaly with a key used from a new source
    When the anomaly's state for typryx is built
    Then the anomaly field carries the signal counts and names no agent, key or door
    And a cloud anomaly's field is what it always was

  # @test:TestANewAgentOnAKeyTheCrewAlreadySharesIsNotAKeyFromANewSource
  Scenario: A new agent on a key the crew already shares is a hire, not a theft
    Given a key two agents already used through the same door
    When a third agent uses it through that door
    Then no key is reported as used from a new source

  # @test:TestAnAgentHiredThreeDaysAgoAtAnEvenPaceIsNotARunaway
  Scenario: An agent is judged on the days it existed
    Given an agent first seen three days before, at ten calls a day
    When it makes ten calls on the day
    Then it is not reported as running away

  # @test:TestOneCallTodayAfterOneCallAMonthAgoIsNotARunaway
  Scenario: A handful of calls is never a runaway
    Given an agent with one call a month ago
    When it makes one call on the day
    Then it is not reported as running away

  # @test:TestFallbackPricedCallsAreLeftOutAsTheSeriesLeavesThemOut
  Scenario: Fallback-priced calls are counted apart, as the series leaves them out
    Given ten ordinary calls and two hundred priced at the gateway's fallback rate on the day
    When the signals are read
    Then the day's calls are ten, the fallback-priced two hundred are counted apart
    And no agent is reported as running away on money the series does not hold

  # @test:TestANewAgentInALoopCarriesItsVolume
  Scenario: A new agent in a loop carries its volume
    Given an agent nobody saw before making 400 calls on the day
    When the signals are read
    Then it is named as new with its calls and spend, and the counts carry the calls

  # @test:TestLongerAnswersAtTheSamePriceAreNotAChangeOfPrice
  Scenario: Longer answers at the same rates are not a change of price
    Given the same rates and a larger share of output tokens on the day
    When the signals are read
    Then no change of price is reported

  # @test:TestAModelThatWasFreeAndNowCostsIsAChangeOfPrice
  Scenario: A model that cost nothing and now costs is a change of price
    Given a model charged nothing in the baseline and charged on the day
    When the signals are read
    Then its price move is reported as from nothing

  # @test:TestABlockedCallOnAKnownKeyFromANewSourceIsNamed
  Scenario: A refused call on a known key from a new source is named
    Given the gateway refusing for identity the calls of an agent a known key was never used by
    When the signals are read
    Then the key is reported as used from a new source, with its refused calls counted

  # @test:TestABaselineFromAnExportWithoutKeysNamesNoKeyAsNew
  Scenario: A baseline from an export without keys names no key as new
    Given an agent whose baseline came from an export written before the key column
    When it calls with its key on the day
    Then the key is not reported as new

  # @test:TestTheSignalListsAreBounded
  Scenario: The counts give at most ten price moves
    Given fifteen models whose price moved
    When the counts are written
    Then ten moves are given and the other five counted

  # @test:TestThePacketsSignalListsAreBoundedAndANewAgentCarriesItsVolume
  Scenario: The packet's lists are bounded
    Given twenty-six agents and twenty-five keys new on the day
    When the packet is built
    Then each list names ten and counts the rest, and a new agent's line carries its calls and spend
