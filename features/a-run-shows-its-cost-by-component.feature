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
  # @test:TestAnUnknownRunHasNoPage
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

  # @test:TestABillRowLongerThanADayIsKeptWholeAndListedApart
  Scenario: A bill row longer than a day is kept whole
    Given a monthly export with one row for the month
    When the money is divided
    Then no run has a part of it
    And it is listed with its amount, service and period

  # @test:TestUsageUnderACommitmentIsDividedByItsEffectiveCostAndItsFeeIsNotCountedAgain
  Scenario: Usage a commitment paid for
    Given a usage row billed at zero with an effective cost, and the fee of its commitment
    When the money is divided
    Then the runs share the effective cost
    And the fee is in no run

  # @test:TestAnAdjustmentIsDividedAsUsageIs
  Scenario: An adjustment is divided as usage is
    Given an adjustment row of an agent's compute
    When the money is divided
    Then the agent's run has it

  # @test:TestMappedMoneyWithNoUsableAgentAndOfOtherCategoriesIsCounted
  Scenario: Money that names no usable agent is counted
    Given mapped rows with no agent tag and with values no agent can have
    When the files are imported
    Then the values are counted in the import's sentence
    And their amount is on a line of its own

  # @test:TestAModelServiceIsNeverARunsComponent
  Scenario: A model service is never a component
    Given a component map that matches a model service
    When the files are imported
    Then no run has that money again
    And the import names the service

  # @test:TestAComponentMapThatCountsMoneyTwiceIsRefusedWhenSavedAndWhenImported
  Scenario: A map that would count money twice is refused
    Given a one-letter prefix, a second equals sign, a repeated rule and a model service by name
    When the setting is saved
    Then each is refused with a sentence

  # @test:TestAChangedMapReachesTheRowsOfAFileThatLeftTheFolder
  # @test:TestAnImportGivesRowsStoredBeforeTheirAgentAndTheirAmount
  Scenario: A changed map reaches rows already stored
    Given stored rows, some of a file that left the folder
    When the map is changed and the folder is imported
    Then every stored row has the component of the new map
    And the rows of the missing file keep their agent and are counted

  # @test:TestOnePeriodInTwoFilesIsNeverDivided
  Scenario: One period in two files is never divided twice
    Given two files that hold the same bill lines
    When they are imported
    Then the days both hold go to no run and the files are named
    And the bill's own pages keep their figures

  # @test:TestARefusedCallGivesNoTimeAndMidnightTakesNothingOfTheNextDay
  # @test:TestIdleTimeInsideARunCounts
  # @test:TestARunsTimeIsItsCallsToTheMillisecondAndTiesAreSettledTheSameWay
  # @test:TestARunsSpanIsItsCallsByTheirInstant
  Scenario: How long a run ran
    Given runs with refused calls, idle days, a last call at midnight and equal lengths
    When a day's money is divided
    Then a run weighs its first to its last call, idle time included
    And a refused call and an ended day give nothing

  # @test:TestEveryMappedMicroDollarIsInExactlyOnePlace
  # @test:TestTheRunsPageShowsWhereEveryMappedAmountWent
  Scenario: Every mapped amount is in one place
    Given any store of runs and bill rows
    When the money is divided
    Then allocated and what is not divided add up to everything the map matches
    And the runs page prints each of them

  # @test:TestARunPageListsOnlyItsOwnAgentsUnallocatedDays
  # @test:TestTheRunsPageListsAHundredUnallocatedRowsAndTheRunPageTwenty
  Scenario: A run page lists its own agents only
    Given many days of several agents with no run
    When the pages are read
    Then a run's page has its agents' days, the newest first
    And a long list is cut and says how many are left out

  # @test:TestAnAmountThatDoesNotFitRefusesTheCloudPartAlone
  # @test:TestARunPageKeepsItsMeasuredFigureWhenTheBillDoesNotFit
  # @test:TestATokenCountThatDoesNotFitIsRefused
  Scenario: A bill that does not fit leaves the measured figure
    Given cloud amounts whose sum does not fit 64 bits
    When the run page is opened
    Then the allocated part is refused with a sentence
    And the measured figure stays

  # @test:TestMoneyNotKnownByKindIsNeverPrintedAsZero
  # @test:TestAMixedRunSaysHowManyTokensEachAmountCovers
  # @test:TestAComponentSaysHowManyOfItsTokensItsMoneyCovers
  # @test:TestARowWhosePartsDoNotHoldTogetherIsNotSplit
  Scenario: Money not known by kind is never zero
    Given a run of rows with and without money by kind
    When the run page is opened
    Then an unknown amount reads "not split"
    And a partly known one says how many tokens it covers

  # @test:TestTheRunPageLabelsWhatIsAnEstimate
  # @test:TestARunSaysWhichOfItsMoneyIsAnEstimateOfTheGateway
  # @test:TestToolResultsAreNeverMoreThanTheWholeInput
  Scenario: What is an estimate says so
    Given a run with fallback-priced and estimated calls
    When the run page is opened
    Then each estimate is labelled and counted
    And an unknown count reads "unknown"

  # @test:TestACreditLargerThanTheUsageIsExplained
  Scenario: A credit larger than the usage
    Given a credit larger than the usage of a run's day
    When the run page is opened
    Then it says why the figure is below the measured one

  # @test:TestARunOfDotsHasALinkABrowserKeeps
  # @test:TestARunOfDotsOpensItsPage
  # @test:TestAViewerReadsARunByComponent
  Scenario: A run named with dots, and a viewer
    Given runs named "." and ".." and a viewer's sign-in
    When the run's link is followed
    Then its page opens

  # @test:TestThePublishedRunCostSetIsTheOneItsHashesName
  Scenario: The published set is the one its hashes name
    Given the copied files and their hashes
    When they are read
    Then each file has its hash
