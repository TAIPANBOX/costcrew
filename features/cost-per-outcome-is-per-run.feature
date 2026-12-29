# language: en

Feature: The cost per outcome is counted by runs, and is a range until every run has an outcome

  An agent sets an outcome on a call, and what succeeds or fails is the run. The
  figure is what every run with an outcome cost, the failed ones included, over
  the runs that succeeded. While some runs have no outcome it is shown as a
  range, and the figure under the rule before stands beside it for one release.

  # @test:TestCostPerOutcomeIsPerRunAndMatchesThePublishedFixture
  # @test:TestThePublishedSetIsTheOneItsSourceNames
  Scenario: The outcomes are the ones TokenFuse publishes for the same trace
    Given the gateway's export and the outcome table published with it
    When the console imports the export
    Then runs, calls, refused calls and cost are the same for every outcome

  # @test:TestEveryFailedRunIsInTheNumerator
  Scenario: What failed runs cost is part of what a success cost
    Given one run that succeeded and two that did not
    When the cost of a successful run is read
    Then it is what all three cost

  # @test:TestTheRangeClosesOnlyWhenEveryRunHasAnOutcome
  # @test:TestTheRangeHoldsOverGeneratedRuns
  Scenario: The range closes only when every run has an outcome
    Given runs with an outcome and something without one
    When the figure is read
    Then it is a range whose lower end is never above its upper end
    And it is one figure once every run has an outcome

  # @test:TestNoSuccessfulRunIsNoFigure
  # @test:TestTheKPIRefusesWithAReasonAndNeverANumber
  # @test:TestThePagesRefuseWithNoSuccessfulRunAndKeepTheOldFigure
  Scenario: With no successful run there is a reason and no number
    Given a month in which no run succeeded
    When the KPI library is read
    Then the cost per outcome refuses and says why

  # @test:TestTheLastOutcomeOfARun
  Scenario: A run ends with its last outcome, and a tie is not guessed
    Given a run whose calls set different outcomes
    When its last outcome is read
    Then the step decides, and the time where steps cannot be compared
    And two different outcomes at one instant are ambiguous

  # @test:TestACallThatNamesNoRunIsMoneyAndNeverARun
  # @test:TestAChargeAloneIsMoneyAndNotARun
  # @test:TestTheUpperFigureIsTheMonthsWholeSpend
  Scenario: Money outside the runs is in the upper end
    Given a call that names no run and a charge whose call was last month
    When the figure is read
    Then both are in the upper end and neither is a run

  # @test:TestARunAcrossTwoMonthsIsEachMonthsOwnPart
  Scenario: A run across two months is in each with that month's part
    Given a run that began in one month and ended in the next
    When each month is read
    Then each has the run with what it cost there, and says that it crossed

  # @test:TestATraceSplitOrReadTwiceGivesTheSameOutcomes
  # @test:TestTheSameMonthRendersTheSameRangeTwentyTimes
  Scenario: A trace split over two files or read twice gives the same outcomes
    Given one trace in one file, in two files and in both
    When each is imported twice
    Then the outcome table is the same every time

  # @test:TestARunOfTwoAgentsIsOneRunAndEachPaysTheirPart
  # @test:TestTheUnitEconomicsPacketCarriesBothRulesPerAgent
  # @test:TestTheUnitEconomicsPacketOfAnAgentWithNoSuccess
  Scenario: A run of two agents is one run, and each pays its own part
    Given a run two agents worked in
    When the month and each agent are read
    Then the month has one run and each agent has it with its own cost

  # @test:TestTheSuccessOutcomesAreTheSettings
  # @test:TestTheLauncherKeepsWhichOutcomesCountAsASuccess
  # @test:TestASuccessSettingThatCannotBeUsedIsAnError
  # @test:TestASettingOrAMonthThatCannotBeUsedRefusesTheFigureAlone
  Scenario: Which outcomes are a success is a setting that a restart keeps
    Given two outcomes named as a success on the connector
    When the console starts again with its folders on the command line
    Then runs that ended with either are counted as successful
    And a setting that cannot be used refuses the figure and never falls back

  # @test:TestThePagesShowTheCostOfASuccessfulRunAsARange
  # @test:TestTheKPIIsARangeWithTheOldFigureBesideIt
  # @test:TestTheKPIsToolGivesTheRangeAndBothRules
  Scenario: Both rules are shown, each with its name
    Given an import with a run that has no outcome
    When the KPI page, the AI page and the analyst's tool are read
    Then each shows the range, what it is made of and the figure under the previous rule

  # @test:TestADifferenceIsStatedOnlyBetweenTwoFiguresCountedAlike
  # @test:TestTheLeadershipTileStatesNoChangeAcrossAnOpenRange
  # @test:TestTheExecutiveLineOfACost
  Scenario: No change is stated between two figures counted differently
    Given two months of which one is an open range or counted by another rule
    When they are compared
    Then both are shown, with no difference and the reason for that

  # @test:TestTheBusinessFeedKeepsItsPlace
  Scenario: A business outcome feed goes before an agent's own outcome
    Given a console with a feed of business outcomes and runs with outcomes
    When the KPI library is read
    Then the figure is the feed's

  # @test:TestAMonthTooLargeToAddUpIsRefusedNeverWrapped
  # @test:TestTwoEndsNeverReadAsOneAmount
  Scenario: Amounts are added whole and rounded once
    Given amounts that do not fit together, and two ends within one cent
    When the figure is read
    Then the first is refused and the second is written in full

  # @test:TestAnActionIsARunInTheRowThatEndedIt
  # @test:TestTheOutcomeTableIsBoundedAndPrintable
  Scenario: The AI page counts a run once
    Given a run whose calls on two models set outcomes
    When the AI page is read
    Then the run is one action, in the row of the call that set the last one
