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
