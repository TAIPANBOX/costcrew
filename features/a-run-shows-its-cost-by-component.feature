Feature: What one run cost, by component

  The model components come from the gateway's rows, compute, memory,
  storage and tools from the cloud bill. Measured, estimated and allocated
  money stand apart.

  # @test:TestComputeForAnAgentDayIsSplitAcrossItsRunsAndSumsExactly
  Scenario: A day's compute is divided among the agent's runs by duration
    Given an agent with three runs of different length and one compute row of the bill
    When the run pages are read
    Then the shares add up to the row to the micro-dollar
    And the longest run takes the remainder

  # @test:TestARunAcrossMidnightAndARunOfOneCallAreSplitByTheirDaysOwnTime
  Scenario: A run over midnight and a run of one call
    Given a run that crosses midnight and a run with a single call
    When a day's money is divided
    Then each run weighs the time it ran in that day, at least one second

  # @test:TestADayWithCloudCostAndNoRunStaysUnallocated
  Scenario: A day with cloud money and no run stays unallocated
    Given cloud money for an agent on a day when it had no run
    When the money is divided
    Then it is listed as not in any run

  # @test:TestTwoRowsOfOneDayAddUpCreditsComeOffAndAReImportChangesNothing
  Scenario: Several rows, a credit and a second import
    Given two compute rows of one day, a credit, a fee and a tax
    When the files are imported twice
    Then the rows add up once, the credit comes off and the fee and tax are in no run

  # @test:TestAnUnmappedOrUntaggedRowIsInNoRunAndATagSpelledDifferentlyIsItsOwn
  Scenario: A row that names no component or no agent is in no run
    Given bill rows with no agent tag, an unmapped service and agents spelled differently
    When the money is divided
    Then each spelling keeps its own money and the others are in no run

  # @test:TestAnAllocationTooLargeToAddUpIsRefused
  Scenario: Amounts too large to add up are refused
    Given bill rows whose sum does not fit 64 bits
    When the money is divided
    Then it is refused and no wrapped figure is shown

  # @test:TestTheModelComponentsMatchThePublishedRunCostFixture
  Scenario: The model components match the gateway's own answers
    Given the gateway's published trace exported as FOCUS 1.5
    When each run is read
    Then its components and tool result estimate match the published ones

  # @test:TestARunFromTheDefaultExportShowsItsTokensAndLeavesItsMoneyUnsplit
  Scenario: The default export has tokens by kind and no money by kind
    Given the same trace in the default export
    When a run is read
    Then its tokens are shown by kind and its money is shown as not split

  # @test:TestAnEstimateIsNeverInsideTheMeasuredTotal
  Scenario: An estimate is never inside a total
    Given a run with a fallback-priced call, a tool result estimate and cloud money
    When the run is read
    Then the measured figure and the figure with the allocated hold no estimate

  # @test:TestAStoreFromBeforeTheCloudColumnsKeepsItsRows
  Scenario: A store from before gains empty columns
    Given a store with cloud rows from before this rule
    When the console starts
    Then the rows are kept, with no agent and no component

  # @test:TestTheRunPageShowsEveryComponentWithItsLabel
  # @test:TestARunIDIsShownAsTextAndAnUnknownRunIsNotFound
  Scenario: The run page shows each figure under its label
    Given an imported run and a cloud bill
    When the run page is opened
    Then measured, estimated and allocated figures each carry their label
    And an unknown run is not found and a run id is shown as text

  # @test:TestTheRunPageSaysWhichSettingTurnsTheComponentsOn
  Scenario: With no component map the page names the setting
    Given a cloud bill imported with no component_map
    When the run page is opened
    Then it names component_map and the 1.5 file
