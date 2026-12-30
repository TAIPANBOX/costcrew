Feature: A measure says meets, misses or no verdict

  A measure with no verdict says which of two reasons it is: there is no data,
  or the target states no number.

  # @test:TestAMeasureHasThreeStatesAndTwoReasonsForNone
  # @test:TestTheKPIPageSaysNoDataApartFromNoNumber
  Scenario: The two reasons are said apart
    Given a refused measure and a measure whose target is a direction
    When the KPI page is read
    Then one says there is no data
    And the other says its target has no number

  # @test:TestAMeasureWithNoNumericTargetIsNeitherMetNorBelow
  # @test:TestTheKPIPageSaysNoNumericTargetWhereThereIsNone
  Scenario: A direction is neither met nor missed
    Given a measure whose target states no number
    When the KPI page is read
    Then it has no verdict
    And it is not counted among the measures meeting their target

  # @test:TestAFloorTargetAtZeroIsMet
  Scenario: A floor reached is met
    Given anomalies were raised and every one has an answer
    When no money is open
    Then "as low as it goes" reads as met
    And with none ever raised, or one not yet answered, it has no verdict

  # @test:TestEveryTargetWithNoNumberIsKnownAsOne
  # @test:TestMeasuresWithNoNumericTargetAreSortedApart
  # @test:TestTheKPIsToolSaysNoNumericTargetWhereThereIsNone
  # @test:TestTheLeadershipPageSaysEachVerdict
  # @test:TestExecutiveSectionSaysEachVerdictInTheWordsOfThePage
  Scenario: Everything that shows a measure agrees
    Given the measures the console ships
    When the page is sorted by verdict, the leadership page and the packet are read and the agents' tool lists them
    Then each says the same verdict in the same words
    And every target without a number or a comparison has none
