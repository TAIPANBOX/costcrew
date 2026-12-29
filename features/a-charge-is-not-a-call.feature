# language: en

Feature: What an export did not carry stays unknown, and a guardrail's charge is spend and not a call

  The gateway's export grows new columns: the step of a run, how many input
  tokens came from the cache, an estimate of the tokens tool results took, and
  a mark on a row that is a second charge for a call, such as a guardrail's.
  An older export has none of them. The console keeps what is missing as
  missing, keeps the newest copy of each call, and counts a charge as money
  and never as a call.

  # @test:TestAnExportWithCacheColumnsFillsThemAndOneWithoutLeavesThemNull
  Scenario: An empty or missing column stays unknown
    Given one export that carries the new columns and one that does not
    When each is imported
    Then the counts the gateway wrote are kept, a written zero among them
    And every count it did not write is unknown, never zero

  # @test:TestANewerExportIsKeptWhicheverFileIsReadLast
  Scenario: A newer export replaces the older copy whichever is read last
    Given a folder with the same calls exported before and after the gateway's upgrade
    When the folder is imported three times, in either order of files
    Then each call and each charge is kept once, from the newer export
    And a row whose optional cells are empty is still kept from the newer export

  # @test:TestTheSameFileReadAgainFillsWhatAnOlderConsoleLeftOut
  Scenario: A file an older console already read fills the new columns
    Given a file with the new columns that an older console imported without them
    When this console imports the folder
    Then the same rows carry the new columns, and no call is added

  # @test:TestStartingTwiceAddsNoColumnTwice
  # @test:TestALargeStoreIsUpgradedInPlace
  Scenario: An existing store is upgraded in place, and starting again changes nothing
    Given a store written by an earlier release
    When the console starts, twice
    Then every row is still there, with the new columns unknown
    And a run's calls are found through the new index

  # @test:TestHostileStepCacheAndEstimateCellsAreRefusedByName
  Scenario: A malformed cell refuses its row by the column's name
    Given an export whose step, count or mark is negative, not a number or empty where the gateway always writes one
    When it is imported
    Then the row is refused and the column is named

  # @test:TestACostOnlyRowIsMoneyAndNotACall
  # @test:TestEveryCountOfCallsLeavesOutAChargeWithNoCall
  # @test:TestTheAWSReconciliationCountsNoCallForACharge
  Scenario: A guardrail's charge is spend everywhere and a call nowhere
    Given a month with a call and the guardrail's charge for it
    When the calls and the money are counted by agent, model, run, door, team and against the cloud bill
    Then the money holds the charge
    And no count of calls does

  # @test:TestAChargeIsNotARunsLastCall
  Scenario: A charge after a refusal does not make a stopped run look finished
    Given a run whose last call was refused and which was charged for a guardrail afterwards
    When a person reads how the run ended
    Then it was stopped by the gateway

  # @test:TestARunOfOnlyAChargeSaysSo
  Scenario: A run with only a charge this month says it made no call
    Given a run whose last call was in the month before and whose charge is in this one
    When a person reads this month's runs
    Then the run says it made no call, only a charge, and names its model and cost

  # @test:TestAFallbackPricedChargeIsNamedAndNotCalledSpend
  # @test:TestThePagesShowFallbackMoneyOfAChargeAlone
  # @test:TestThePacketNamesAFallbackPricedCharge
  Scenario: A charge priced at the fallback rate is shown apart, never hidden
    Given a month whose only fallback-priced row is a charge with no call of its own
    When the import reports, a person opens the pages or an analyst receives the packet
    Then the amount is shown as an estimate kept out of spend

  # @test:TestARunOnAStoreFromAnOlderReleaseStillReadsTheAIDesk
  # @test:TestTheBenchBringsAnOlderStoresAICallsUpToDate
  Scenario: The runner started before the upgraded console still reads the AI desk
    Given a store an older release left, without the new columns
    When the runner or the bench opens it first
    Then the columns are there and the analyst's packet holds the AI desk's month

  # @test:TestCostPerOutcomeKeepsAChargeAndCountsItsTagOnce
  Scenario: Cost per outcome holds the charge and counts its tag once
    Given a tagged call and its guardrail's charge, which repeats the tag
    When the cost per outcome is worked out
    Then the charge is in the cost and one outcome is counted
    And an agent that only paid a charge stays in the cost

  # @test:TestAToolResultEstimateReachesNoFigure
  Scenario: An estimate of tool-result tokens changes no figure
    Given an export whose estimate of tool-result tokens is enormous
    When the month is counted
    Then tokens, money and calls are what they are without it

  # @test:TestTheAIPageShowsAChargeWithNoCallAsSpendAndNotAsACall
  # @test:TestThePacketsNameAChargeWithNoCallAsSpendAndNotAsACall
  # @test:TestTheChargesWithNoCallAreShownByThemselves
  Scenario: The page and the analyst's packet say what the charges are
    Given a month with a guardrail's charge
    When a person opens the AI spend page, or an analyst receives the packet
    Then the charge is named with its count and amount, as spend and not as a call

  # @test:TestAChargeWithNoCallIsInTheDropsMoneyAndNotInItsCalls
  Scenario: The Cloudability drop holds the whole month's money
    Given an agent whose only row on a day is a guardrail's charge
    When the drop is written
    Then the charge has a row, measured in charges and with no call
