# language: en

Feature: The cost per outcome is counted by runs, and is a range until every run has an outcome

  An agent sets an outcome on a call, and what succeeds or fails is the run. The
  figure is what every run with an outcome cost, the failed ones included, over
  the runs that succeeded. While some runs have no outcome it is shown as a
  range.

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
  # @test:TestThePagesRefuseWithNoSuccessfulRun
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
  # @test:TestTheUnitEconomicsPacketCarriesEachAgentsFigure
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
  # @test:TestTheKPIIsARangeFromThePublishedTrace
  # @test:TestTheKPIsToolGivesTheRange
  # @test:TestThePagesShowTheCostOfASuccessfulRunAsARange
  Scenario: One figure is shown, by runs
    Given an import with a run that has no outcome
    When the KPI page, the AI page and the analyst's tool are read
    Then each shows the range and what it is made of
    And none shows a figure counted by tagged calls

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

  # @test:TestAFigureThatLeavesAnEstimateOutSaysSo
  # @test:TestAnAgentsEstimateIsInItsOwnFigure
  # @test:TestEveryPageNamesTheEstimateTheFigureLeavesOut
  # @test:TestTheUnitEconomicsPacketNamesEachAgentsOwnFigureAndEstimate
  # @test:TestTheExecutiveLineOfAnOpenFigureKeepsItsNote
  # @test:TestTheKPIsToolGivesTheRange
  Scenario: A figure that leaves an estimate out says how much
    Given successful runs of which some were priced at the gateway's fallback rate
    When the figure is read on any page, in a packet or by the tool
    Then it names the amount it leaves out and says that it is too low
    And it never reads as closed

  # @test:TestAMonthOfEstimatesOnlyIsRefusedAndNeverAZero
  Scenario: A month of nothing but estimates has no figure
    Given successful runs whose every amount is an estimate
    When the figure is read
    Then it is refused with the amount and the reason, and is not a zero

  # @test:TestAFeedsCostNamesTheEstimateItLeavesOut
  # @test:TestNoChangeIsStatedAcrossALeftOutEstimate
  # @test:TestADoorsSpendNamesItsEstimate
  # @test:TestTheDoorsNameWhatIsNotInTheirSpend
  # @test:TestTheRunsNotListedNameTheirEstimate
  # @test:TestTheMeanOfARowOfEstimatesIsNoFigure
  Scenario: Every figure that counts what it does not price says so
    Given a cost by a business feed, by gateway door and by outcome, each with an estimate left out
    When each is read
    Then the estimate is named beside it

  # @test:TestARunWithNoRowOnTheAIPageIsNamed
  # @test:TestTheActionsColumnLosesNoRunAndPrintsNoZero
  Scenario: No run is lost from the actions on the AI page
    Given a run whose outcome was set by a call that is in no row of the table
    When the AI page is read
    Then the run is named under the table
    And a row with no action has no cost per action

  # @test:TestARefusedFigureKeepsTheActions
  # @test:TestASettingThatCannotBeUsedKeepsTheActions
  # @test:TestTheAIPageOpensOnAMonthTooLargeToAddUp
  Scenario: A refused figure takes nothing else with it
    Given a month whose amounts do not fit together, or a setting that cannot be used
    When the AI page is read
    Then the figure is refused with the reason and the actions are still counted

  # @test:TestTheRefusalWithNoSuccessfulRunNamesTheFallbackAmount
  Scenario: A refusal for want of a successful run names the estimate
    Given a month with no successful run and an amount priced at the fallback rate
    When the cost per outcome is read
    Then the refusal names that amount and says it is an estimate and not a bill

  # @test:TestAFeedWhoseTeamsSpentOnlyAtTheFallbackRateSaysSo
  Scenario: A feed whose teams spent only at the fallback rate is refused, not replaced
    Given a business outcome feed whose units' spend was all priced at the fallback rate
    When the KPI library is read
    Then the cost per outcome refuses and says so
    And it does not give the figure per successful run in its place

  # @test:TestPriceBasesRefusesATotalPastSixtyFourBits
  # @test:TestTheAIPageRefusesThePriceBasisItCannotAdd
  # @test:TestTheAISpendSectionRefusesATotalItCannotAdd
  Scenario: A price basis total too large to hold is refused
    Given calls whose amounts do not fit in 64 bits together
    When the AI page or the analyst's packet adds them up
    Then it says the total is too large and prints no wrapped figure
