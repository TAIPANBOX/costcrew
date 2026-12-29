Feature: How much of the input came from the cache, and an outcome by model

  The cache hit rate is weighted by tokens over the calls that carry cache
  counts. An outcome by model is an observation over enough runs, or nothing.

  # @test:TestCacheHitRateCountsOnlyCallsThatCarryCacheColumns
  Scenario: Calls with no cache counts are left out and counted
    Given a month where some calls carry cache counts and some do not
    When the cache hit rate is read
    Then it is taken over the calls that carry them
    And it says how many do not

  # @test:TestACallWithOutputAloneIsInNeitherSideOfTheCacheShare
  # @test:TestTheCacheFigureIsTheSameFromEitherShapeOfTheExport
  Scenario: A call with output alone does not make the figure depend on the file
    Given one trace exported in the default shape and in the FOCUS 1.5 shape
    When each is imported and the cache hit rate is read
    Then the figure and its coverage are the same

  # @test:TestAMonthWithNoCacheCountsRefusesTheCacheHitRate
  Scenario: A month with no cache counts is refused
    Given a month where no call carries cache counts
    When the cache hit rate is read
    Then it refuses and names the version of TokenFuse that writes them

  # @test:TestAMonthOfTooManyTokensIsRefusedNeverWrapped
  Scenario: Token counts too large to add up are refused
    Given calls whose token counts do not fit in 64 bits together
    When the cache hit rate is read
    Then it refuses and prints no wrapped figure

  # @test:TestThePagesShowTheCacheHitRateOfThePublishedTrace
  Scenario: The pages show the rate of the published trace with its coverage
    Given the published trace is imported
    When the AI page, the KPI page and the runs page are read
    Then the rate is shown with how many calls it was taken over
    And no success rate is shown for a model with fewer than 30 runs

  # @test:TestOutcomeByModelRefusesUnderThirtyRuns
  Scenario: Under thirty runs a model has no figure
    Given an agent with 29 runs on one model
    When the outcome by model is read
    Then the row says there are too few runs
    And with one more run it has a figure

  # @test:TestARunThatSwitchedModelsIsInNoModelsRow
  Scenario: A run that switched models is in no model's row
    Given a run that called two models
    When the outcome by model is read
    Then that run is counted under neither

  # @test:TestOutcomeByModelCountsRunsAsTheMonthsOutcomesDo
  # @test:TestOutcomeByModelKeepsTheFallbackEstimateApart
  Scenario: Runs are counted the way the month's outcomes count them
    Given runs with successes, failures, a charge and an amount priced at the fallback rate
    When the outcome by model is read
    Then each run counts once under its outcome
    And the estimate is named beside the cost and not inside it

  # @test:TestTheModelTableShowsAFigureFromThirtyRunsAndEscapesTheFilesNames
  Scenario: Names from a file are escaped, and the rows with too few runs are bounded
    Given a file naming agents and models with markup and many pairs with one run
    When the runs page is read
    Then the names are shown as text
    And the pairs past the limit are counted and not listed
